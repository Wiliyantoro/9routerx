// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browserlogin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Virtual display (D): a Linux host with no display — a Docker image, a VPS
// over SSH — cannot open the headed browser a web-login needs. Xvfb gives
// that host a display to launch against: useful exactly when the provider's
// profile is persistent, where a warm session lets the flow capture without
// human interaction. Providers that need the operator to type credentials
// (gemini-web's Google sign-in) stay refused on a displayless host: an
// invisible browser cannot be signed in to.

// MISSING_DISPLAY_MESSAGE is the refusal text for a provider that needs the
// operator's eyes.
var MISSING_DISPLAY_MESSAGE = "Missing X server or $DISPLAY: a headed browser needs a display. Install Xvfb (apt-get install xvfb) or run with xvfb-run, or paste the credential manually."

// xvfbStartTimeout bounds the wait for Xvfb to report its display number.
const xvfbStartTimeout = 5 * time.Second

// xvfbArgs is the argument vector the virtual display runs with: -displayfd
// makes Xvfb pick a free display and print the number to the file
// descriptor the parent supplies.
func xvfbArgs() []string {
	return []string{"-displayfd", "3", "-screen", "0", "1280x1024x24", "-nolisten", "tcp"}
}

// parseDisplayFDOutput reads the display number Xvfb prints to the displayfd
// pipe: a line of digits, possibly with trailing whitespace. Empty when the
// output carries no number yet.
func parseDisplayFDOutput(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if n := 0; len(line) > 0 && isDigits(line) {
			_, _ = fmt.Sscanf(line, "%d", &n)
			if n >= 0 {
				return fmt.Sprintf(":%d", n)
			}
		}
	}
	return ""
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

type virtualDisplay struct {
	cmd     *exec.Cmd
	display string
	// done is closed once the Xvfb process has exited and been reaped.
	done chan struct{}
	// refs counts the logins currently using the display. Guarded by
	// virtualDisplayMu.
	refs int
}

// running reports whether the Xvfb process started for this display is still
// alive. A display built without a done channel (unit tests) is assumed alive.
func (d *virtualDisplay) running() bool {
	if d == nil {
		return false
	}
	if d.done == nil {
		return true
	}
	select {
	case <-d.done:
		return false
	default:
		return true
	}
}

var (
	virtualDisplayMu  sync.Mutex
	virtualDisplayCur *virtualDisplay
	// virtualDisplayStarter is the seam tests stand in for; production runs
	// startXvfbProcess.
	virtualDisplayStarter = startXvfbProcess
)

// startXvfbProcess spawns Xvfb and reads the display number it prints.
func startXvfbProcess() (*virtualDisplay, error) {
	if _, err := exec.LookPath("Xvfb"); err != nil {
		return nil, errors.New("xvfb not found — install it (apt-get install xvfb) to run a web-login on a displayless host")
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("create the displayfd pipe: %w", err)
	}
	defer func() { _ = reader.Close() }()

	cmd := exec.CommandContext(context.Background(), "Xvfb", xvfbArgs()...)
	cmd.ExtraFiles = []*os.File{writer} // the child's fd 3
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("xvfb exited — %w", err)
	}
	_ = writer.Close() // the parent only reads; EOF means Xvfb died

	displayCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		buf := make([]byte, 64)
		var acc strings.Builder
		for {
			n, rerr := reader.Read(buf)
			if n > 0 {
				acc.Write(buf[:n])
				if display := parseDisplayFDOutput(acc.String()); display != "" {
					displayCh <- display
					return
				}
			}
			if rerr != nil {
				errCh <- errors.New("xvfb exited before reporting a display")
				return
			}
		}
	}()

	select {
	case display := <-displayCh:
		done := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			close(done)
		}()
		return &virtualDisplay{cmd: cmd, display: display, done: done}, nil
	case err := <-errCh:
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return nil, fmt.Errorf("xvfb exited — %w", err)
	case <-time.After(xvfbStartTimeout):
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return nil, errors.New("xvfb start timeout")
	}
}

// ensureVirtualDisplay returns a running virtual display on a displayless
// Linux host, reusing the one it already started. Any other platform — and
// any host with a real display — returns nil, meaning "no virtual display
// needed".
func ensureVirtualDisplay(ctx context.Context) (display string, stop func(), err error) {
	if runtime.GOOS != "linux" {
		return "", nil, nil
	}
	if hasDisplayEnv() {
		return "", nil, nil
	}
	virtualDisplayMu.Lock()
	defer virtualDisplayMu.Unlock()
	cur, err := acquireVirtualDisplayLocked()
	if err != nil {
		return "", nil, err
	}
	return cur.display, stopFuncForDisplay(cur), nil
}

// acquireVirtualDisplayLocked returns the running display, starting one when
// none is running. A stopped display is restarted: there is deliberately no
// permanent "already tried" latch, so a transient start failure stays
// retryable. The caller must hold virtualDisplayMu.
func acquireVirtualDisplayLocked() (*virtualDisplay, error) {
	if virtualDisplayCur != nil {
		if virtualDisplayCur.running() {
			virtualDisplayCur.refs++
			return virtualDisplayCur, nil
		}
		// Xvfb exited on its own: drop the stale handle and start a new one.
		virtualDisplayCur = nil
	}
	cur, err := virtualDisplayStarter()
	if err != nil {
		return nil, err
	}
	cur.refs = 1
	virtualDisplayCur = cur
	return cur, nil
}

// stopFuncForDisplay returns the cleanup callback for one acquired display.
// It only stops the display it was handed, and only after every login that
// acquired it has released it, so a login finishing early cannot stop the
// display another login still uses.
func stopFuncForDisplay(cur *virtualDisplay) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			stopVirtualDisplayFor(cur)
		})
	}
}

func stopVirtualDisplay() {
	virtualDisplayMu.Lock()
	defer virtualDisplayMu.Unlock()
	stopVirtualDisplayLocked(virtualDisplayCur)
	virtualDisplayCur = nil
}

func stopVirtualDisplayFor(cur *virtualDisplay) {
	virtualDisplayMu.Lock()
	defer virtualDisplayMu.Unlock()
	if cur == nil || virtualDisplayCur != cur {
		return
	}
	if cur.refs > 1 {
		cur.refs--
		return
	}
	stopVirtualDisplayLocked(cur)
	cur.refs = 0
	virtualDisplayCur = nil
}

func stopVirtualDisplayLocked(cur *virtualDisplay) {
	if cur == nil {
		return
	}
	if cur.cmd != nil && cur.cmd.Process != nil {
		_ = cur.cmd.Process.Kill()
	}
	if cur.done != nil {
		select {
		case <-cur.done:
		case <-time.After(time.Second):
		}
	}
}

// hasDisplayEnv reports whether the process environment names a usable
// display.
func hasDisplayEnv() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// displayEnvWithVirtual returns the launch environment for a displayless
// Linux host: the resolved environment plus the virtual display's DISPLAY.
func displayEnvWithVirtual(base []string, display string) []string {
	env := make([]string, 0, len(base)+1)
	for _, entry := range base {
		if !strings.HasPrefix(entry, "DISPLAY=") {
			env = append(env, entry)
			continue
		}
		// An empty DISPLAY= is not a usable display: hasDisplayEnv treats it as
		// unset, so drop it and let the virtual one be exported below.
		if entry != "DISPLAY=" {
			return base
		}
	}
	return append(env, "DISPLAY="+display)
}

var _ = context.Background
