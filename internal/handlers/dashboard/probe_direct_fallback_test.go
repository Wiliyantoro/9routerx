package dashboard

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yanstd888/9routerx/internal/proxy"
)

type probeStubTransport struct {
	err   error
	calls *int32
}

func (t probeStubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.calls != nil {
		atomic.AddInt32(t.calls, 1)
	}
	if t.err != nil {
		return nil, t.err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("ok")),
		Request:    req,
	}, nil
}

func TestConnectionProbeDoesNotReplayAssignedProxyDirect(t *testing.T) {
	origDirect := directProbeClient
	defer func() { directProbeClient = origDirect }()

	var directCalls int32
	directProbeClient = &http.Client{Transport: probeStubTransport{calls: &directCalls}}

	client := &http.Client{Transport: probeStubTransport{err: errors.New("proxy connect failed")}}
	client = proxy.ForbidDirectReplay(client)
	if _, _, err := connectionProbeDo(context.Background(), client, http.MethodGet, "https://provider.example/v1/models", nil, nil); err == nil {
		t.Fatal("expected assigned-proxy probe failure to surface")
	}
	if directCalls != 0 {
		t.Fatalf("directProbeClient called %d times for assigned proxy", directCalls)
	}
}

func TestConnectionProbeKeepsAmbientProxyFallback(t *testing.T) {
	origDirect := directProbeClient
	defer func() { directProbeClient = origDirect }()

	var directCalls int32
	directProbeClient = &http.Client{Transport: probeStubTransport{calls: &directCalls}}

	client := &http.Client{Transport: probeStubTransport{err: errors.New("proxy connect failed")}}
	status, _, err := connectionProbeDo(context.Background(), client, http.MethodGet, "https://provider.example/v1/models", nil, nil)
	if err != nil || status != http.StatusOK {
		t.Fatalf("ambient proxy fallback failed: status=%d err=%v", status, err)
	}
	if directCalls != 1 {
		t.Fatalf("directProbeClient called %d times, want 1", directCalls)
	}
}
