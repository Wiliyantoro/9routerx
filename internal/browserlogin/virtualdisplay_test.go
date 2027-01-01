// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browserlogin

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

// The virtual-display unit checks (D): the argument vector, the displayfd
// number parse, and the environment patching — everything that does not
// need an Xvfb binary (CI carries none; the integration lives on the host).

func TestXvfbArgs(t *testing.T) {
	args := xvfbArgs()
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-displayfd 3") {
		t.Errorf("displayfd missing: %v", args)
	}
	if !strings.Contains(joined, "-nolisten tcp") {
		t.Errorf("nolisten tcp missing: %v", args)
	}
	if !strings.Contains(joined, "-screen 0 1280x1024x24") {
		t.Errorf("screen missing: %v", args)
	}
}

func TestParseDisplayFDOutput(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"99\n", ":99"},
		{"  7  \n", ":7"},
		{"12", ":12"},
		{"", ""},
		{"xvfb starting\n", ""},
	}
	for _, tc := range cases {
		if got := parseDisplayFDOutput(tc.in); got != tc.want {
			t.Errorf("parseDisplayFDOutput(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDisplayEnvWithVirtual(t *testing.T) {
	base := []string{"PATH=/usr/bin", "HOME=/root"}
	got := displayEnvWithVirtual(base, ":7")
	if len(got) != 3 || got[2] != "DISPLAY=:7" {
		t.Errorf("env = %v", got)
	}
	// An environment that already names a display keeps it.
	withDisplay := []string{"PATH=/usr/bin", "DISPLAY=:0"}
	got = displayEnvWithVirtual(withDisplay, ":7")
	if len(got) != 2 || !strings.Contains(strings.Join(got, " "), "DISPLAY=:0") {
		t.Errorf("existing DISPLAY overridden: %v", got)
	}
	// An empty DISPLAY is not a display: it is dropped and the virtual one is
	// exported instead.
	got = displayEnvWithVirtual([]string{"PATH=/usr/bin", "DISPLAY="}, ":7")
	if len(got) != 2 || got[0] != "PATH=/usr/bin" || got[1] != "DISPLAY=:7" {
		t.Errorf("empty DISPLAY suppressed the virtual display: %v", got)
	}
	got = displayEnvWithVirtual([]string{"DISPLAY="}, ":7")
	if len(got) != 1 || got[0] != "DISPLAY=:7" {
		t.Errorf("env = %v, want a single virtual DISPLAY", got)
	}
}

// A real display short-circuits the whole mechanism on every platform: the
// environment names a display, so nothing is started.
func TestEnsureVirtualDisplaySkipsRealDisplays(t *testing.T) {
	t.Setenv("DISPLAY", ":5")
	display, stop, err := ensureVirtualDisplay(context.Background())
	if err != nil {
		t.Fatalf("ensure errored: %v", err)
	}
	if display != "" || stop != nil {
		t.Errorf("a real display started a virtual one: %q", display)
	}
}

// On Windows the desktop always has a display: the mechanism never runs.
func TestEnsureVirtualDisplayNeverRunsOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows-only assertion")
	}
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	display, stop, err := ensureVirtualDisplay(context.Background())
	if err != nil {
		t.Fatalf("ensure errored: %v", err)
	}
	if display != "" || stop != nil {
		t.Errorf("windows started a virtual display: %q", display)
	}
}

// A shared display is stopped only after every login that acquired it has
// released it, and one login's callback is idempotent.
func TestVirtualDisplayStopsAfterLastRelease(t *testing.T) {
	virtualDisplayMu.Lock()
	virtualDisplayCur = &virtualDisplay{display: ":99"}
	first, err := acquireVirtualDisplayLocked()
	if err != nil {
		virtualDisplayMu.Unlock()
		t.Fatalf("acquire: %v", err)
	}
	second, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if first != second || first.refs != 2 {
		t.Fatalf("acquisitions not shared: first=%p second=%p refs=%d", first, second, first.refs)
	}
	t.Cleanup(func() {
		virtualDisplayMu.Lock()
		virtualDisplayCur = nil
		virtualDisplayMu.Unlock()
	})

	stopFirst := stopFuncForDisplay(first)
	stopSecond := stopFuncForDisplay(second)

	stopFirst()
	virtualDisplayMu.Lock()
	stillRunning, refs := virtualDisplayCur == first, first.refs
	virtualDisplayMu.Unlock()
	if !stillRunning || refs != 1 {
		t.Fatalf("first release stopped a shared display: running=%v refs=%d", stillRunning, refs)
	}

	// The same callback cannot release another login's reference.
	stopFirst()
	virtualDisplayMu.Lock()
	stillRunning, refs = virtualDisplayCur == first, first.refs
	virtualDisplayMu.Unlock()
	if !stillRunning || refs != 1 {
		t.Fatalf("duplicate release changed refs: running=%v refs=%d", stillRunning, refs)
	}

	stopSecond()
	virtualDisplayMu.Lock()
	gone := virtualDisplayCur == nil
	virtualDisplayMu.Unlock()
	if !gone {
		t.Fatal("last release left the display running")
	}
}
