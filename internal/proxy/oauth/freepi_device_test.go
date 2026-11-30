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

// TestFreepiDeviceFlowConsentBeforePoll pins the upstream ordering contract:
// consent must be recorded before the first token poll, otherwise every poll
// answers 403 consent_required and the device session can never complete.
func TestFreepiDeviceFlowConsentBeforePoll(t *testing.T) {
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
	_, err := flow.Start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = flow.Poll(context.Background(), "sess-2")
	if err == nil {
		t.Fatal("consent failure must abort the flow")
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
