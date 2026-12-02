// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestFreepiDeviceFlowConsentInStart pins the revised ordering (FP-1): consent
// is recorded ONCE in Start() immediately after the device-code request, and
// Poll() only talks to /auth/token.
func TestFreepiDeviceFlowConsentInStart(t *testing.T) {
	calls := []string{}
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		calls = append(calls, r.URL.Path)
		switch r.URL.Path {
		case "/auth/github/device":
			return jsonResponse(http.StatusOK, `{"session_id":"sess-1","expires_in":899,"verification_uri":"https://freepi.ai/activate","verification_uri_complete":"https://freepi.ai/activate?code=ABCD","user_code":"ABCD","interval":5}`)
		case "/auth/consent":
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), `"consent_version":"4"`) {
				t.Errorf("consent body = %s, want consent_version 4", b)
			}
			return jsonResponse(http.StatusOK, `{"ok":true}`)
		case "/auth/token":
			return jsonResponse(http.StatusOK, `{"access_token":"fixture-token","refresh_token":"fixture-refresh","expires_in":899}`)
		}
		return jsonResponse(http.StatusNotFound, `{}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	code, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if code.SessionID != "sess-1" || code.UserCode != "ABCD" || code.VerificationURIComplete == "" {
		t.Fatalf("device code = %+v", code)
	}
	result, err := flow.Poll(context.Background(), code.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if result.AccessToken != "fixture-token" || result.ExpiresIn != 899 {
		t.Fatalf("result = %+v", result)
	}
	// Start(): device -> consent. Poll(): token only. Consent must land before
	// any token poll (FP-1) and must never repeat per poll.
	if len(calls) != 3 || calls[0] != "/auth/github/device" || calls[1] != "/auth/consent" || calls[2] != "/auth/token" {
		t.Fatalf("call order = %v, want device -> consent -> token", calls)
	}
}

// TestFreepiDeviceFlowConsentFailedStops pins that a failed consent aborts the
// flow without polling: a session that cannot record consent is unusable.
func TestFreepiDeviceFlowConsentFailedStops(t *testing.T) {
	calls := []string{}
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		calls = append(calls, r.URL.Path)
		if r.URL.Path == "/auth/consent" {
			return jsonResponse(http.StatusForbidden, `{"code":"consent_required"}`)
		}
		return jsonResponse(http.StatusOK, `{"session_id":"sess-2","expires_in":899}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	// FP-1: consent failure fails Start() itself, so no user code is ever
	// handed to the UI for a session that can only answer 403.
	code, err := flow.Start(context.Background())
	if err == nil {
		t.Fatalf("Start returned a device code despite consent failure: %+v", code)
	}
	for _, c := range calls {
		if c == "/auth/token" {
			t.Fatal("token polled after consent failure")
		}
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(status int, body string) (*http.Response, error) {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

// Compile-time guard that time is used by the poll implementation.
var _ = time.Second
var _ = fmt.Sprintf
var _ = errors.New

// TestFreepiPollPendingIsRetried pins F-1: upstream FreePI signals PENDING with
// HTTP 200 and body {"status":"pending"} — not 202/404/429. A 200-pending that
// falls through to the token decoder yields an empty AccessToken, and the
// retry loop in device.go only re-polls on a message containing "pending", so
// the device flow aborted with "token poll returned no access_token" instead
// of waiting for the operator to finish GitHub login. Both the 200-pending
// shape and the real success shape are pinned.
func TestFreepiPollPendingIsRetried(t *testing.T) {
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/auth/github/device":
			return jsonResponse(http.StatusOK, `{"session_id":"sess-1","expires_in":899}`)
		case "/auth/consent":
			return jsonResponse(http.StatusOK, `{"ok":true}`)
		case "/auth/token":
			return jsonResponse(http.StatusOK, `{"status":"pending"}`)
		}
		return jsonResponse(http.StatusNotFound, `{}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	code, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	result, err := flow.Poll(context.Background(), code.SessionID)
	if err == nil {
		t.Fatalf("Poll returned a result for a pending poll: %+v", result)
	}
	// The sentinel the handler's retry loop matches on must be stable.
	if !strings.Contains(err.Error(), "authorization_pending") {
		t.Fatalf("error = %q, want the authorization_pending sentinel so device.go keeps polling", err.Error())
	}
}

// TestFreepiPollCaseInsensitivePending pins that the status is matched
// case-insensitively: a service that answers "Pending" is not served by a
// strict equality check.
func TestFreepiPollCaseInsensitivePending(t *testing.T) {
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/auth/github/device":
			return jsonResponse(http.StatusOK, `{"session_id":"sess-1","expires_in":899}`)
		case "/auth/consent":
			return jsonResponse(http.StatusOK, `{"ok":true}`)
		case "/auth/token":
			return jsonResponse(http.StatusOK, `{"status":"Pending"}`)
		}
		return jsonResponse(http.StatusNotFound, `{}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	code, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flow.Poll(context.Background(), code.SessionID); err == nil || !strings.Contains(err.Error(), "authorization_pending") {
		t.Fatalf("error = %v, want authorization_pending for a case-mismatched pending status", err)
	}
}

// TestFreepiPollConsentRequiredIsHardError pins the opposite direction: a 403
// consent_required is a real error the operator must act on, not something the
// retry loop hammers every few seconds.
func TestFreepiPollConsentRequiredIsHardError(t *testing.T) {
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/auth/github/device":
			return jsonResponse(http.StatusOK, `{"session_id":"sess-1","expires_in":899}`)
		case "/auth/consent":
			return jsonResponse(http.StatusOK, `{"ok":true}`)
		case "/auth/token":
			return jsonResponse(http.StatusForbidden, `{"code":"consent_required"}`)
		}
		return jsonResponse(http.StatusNotFound, `{}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	code, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = flow.Poll(context.Background(), code.SessionID)
	if err == nil {
		t.Fatal("a 403 consent_required was reported as a successful poll")
	}
	if strings.Contains(err.Error(), "authorization_pending") {
		t.Fatalf("error = %q, want a real error rather than the retry sentinel", err.Error())
	}
}

// TestFreepiPollBadRequestIsHardError pins F-2's 400 path: a malformed body
// answers {"code":"bad_request"} and must surface as an error, not a pending
// retry — the live probe confirmed this shape.
func TestFreepiPollBadRequestIsHardError(t *testing.T) {
	client := &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/auth/github/device":
			return jsonResponse(http.StatusOK, `{"session_id":"sess-1","expires_in":899}`)
		case "/auth/consent":
			return jsonResponse(http.StatusOK, `{"ok":true}`)
		case "/auth/token":
			return jsonResponse(http.StatusBadRequest, `{"code":"bad_request","message":"invalid body"}`)
		}
		return jsonResponse(http.StatusNotFound, `{}`)
	})}
	flow := NewFreepiDeviceFlow(client)
	code, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = flow.Poll(context.Background(), code.SessionID)
	if err == nil {
		t.Fatal("a 400 bad_request was reported as a successful poll")
	}
	if strings.Contains(err.Error(), "authorization_pending") {
		t.Fatalf("error = %q, want a real error rather than the retry sentinel", err.Error())
	}
}
