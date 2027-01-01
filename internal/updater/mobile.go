// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yanstd888/9routerx/internal/log"
)

// The update path is bounded in layers, not by one wall-clock number. A phone
// link can take minutes to move a 50 MB asset while stalling for tens of
// seconds at a time; http.Client.Timeout cannot tell those two apart.
const (
	defaultUpdateIdleTimeout     = 60 * time.Second
	defaultUpdateDownloadTimeout = 600 * time.Second
	defaultUpdateCheckTimeout    = 30 * time.Second
	updateAssetLimit             = 150 << 20
	updateProgressInterval       = 5 * time.Second
)

// Retry gaps. The manifest/checksum fetches are small and get one retry; the
// binary gets longer gaps because each attempt may have moved real bytes.
var (
	checkRetryDelays    = []time.Duration{3 * time.Second}
	downloadRetryDelays = []time.Duration{2 * time.Second, 8 * time.Second, 30 * time.Second}
)

// envSeconds parses a positive whole-second env knob, falling back to def for
// empty, non-numeric, zero or negative values. Same forgiving contract as
// AUTO_UPDATE_INTERVAL_HOURS: a broken value never panics an update.
func envSeconds(key string, def time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	return time.Duration(n) * time.Second
}

func updateIdleTimeout() time.Duration {
	return envSeconds("UPDATE_IDLE_TIMEOUT_SECS", defaultUpdateIdleTimeout)
}

func updateDownloadTimeout() time.Duration {
	return envSeconds("UPDATE_DOWNLOAD_TIMEOUT_SECS", defaultUpdateDownloadTimeout)
}

func updateCheckTimeout() time.Duration {
	return envSeconds("UPDATE_CHECK_TIMEOUT_SECS", defaultUpdateCheckTimeout)
}

// updateUseProxy is opt-in: the guarded transport stays direct by default so
// the anti-SSRF posture is unchanged for every existing user.
func updateUseProxy() bool {
	b, err := strconv.ParseBool(strings.TrimSpace(os.Getenv("UPDATE_USE_PROXY")))
	return err == nil && b
}

// retryableUpdateError marks a failure that may succeed on another attempt
// (network error, timeout, HTTP 5xx, 429). Anything unwrapped is permanent.
type retryableUpdateError struct{ err error }

func (e *retryableUpdateError) Error() string { return e.err.Error() }
func (e *retryableUpdateError) Unwrap() error { return e.err }

func retryable(err error) error {
	if err == nil {
		return nil
	}
	return &retryableUpdateError{err: err}
}

func isRetryableUpdateError(err error) bool {
	var r *retryableUpdateError
	return errors.As(err, &r)
}

// assetStatusError keeps the historical "download asset returned status N"
// message while letting the caller tell it apart from a transport failure.
type assetStatusError struct{ status int }

func (e *assetStatusError) Error() string {
	return fmt.Sprintf("download asset returned status %d", e.status)
}

// statusIsTransient is the one place the retry policy for HTTP statuses lives.
func statusIsTransient(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// classifyTransportError retries a flaky link but not a policy refusal: a
// blocked host or a non-HTTPS URL will not become allowed on the next try.
func classifyTransportError(err error) error {
	msg := err.Error()
	for _, permanent := range []string{"blocked", "not allowed", "must use HTTPS", "cloud metadata endpoint"} {
		if strings.Contains(msg, permanent) {
			return err
		}
	}
	return retryable(err)
}

// retryUpdate runs fn once and then once per delay while fn keeps returning a
// retryable error. A cancelled parent context ends the loop immediately: the
// caller's deadline is not extended by retries.
func retryUpdate(ctx context.Context, label string, delays []time.Duration, fn func(context.Context) error) error {
	var err error
	for attempt := 0; ; attempt++ {
		err = fn(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil || !isRetryableUpdateError(err) || attempt >= len(delays) {
			return err
		}
		delay := delays[attempt]
		log.Info("updater", "update attempt failed, retrying",
			"operation", label, "attempt", attempt+1, "maxAttempts", len(delays)+1,
			"retryIn", delay.String(), "error", err)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
	}
}

// idleTimeoutReader treats a connection as dead only when no byte arrived for
// the whole idle window. The watchdog cancels the attempt context, which
// unblocks the in-flight Read; a later attempt can resume from the part file.
type idleTimeoutReader struct {
	r      io.Reader
	idle   time.Duration
	mu     sync.Mutex
	last   time.Time
	done   chan struct{}
	once   sync.Once
	onIdle func()
}

func newIdleTimeoutReader(r io.Reader, idle time.Duration, onIdle func()) *idleTimeoutReader {
	w := &idleTimeoutReader{r: r, idle: idle, last: time.Now(), done: make(chan struct{}), onIdle: onIdle}
	go w.watch()
	return w
}

func (w *idleTimeoutReader) watch() {
	tick := w.idle / 4
	if tick < 100*time.Millisecond {
		tick = 100 * time.Millisecond
	}
	if tick > time.Second {
		tick = time.Second
	}
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-w.done:
			return
		case <-ticker.C:
			w.mu.Lock()
			stalled := time.Since(w.last) >= w.idle
			w.mu.Unlock()
			if stalled {
				w.onIdle()
				return
			}
		}
	}
}

func (w *idleTimeoutReader) Read(p []byte) (int, error) {
	n, err := w.r.Read(p)
	if n > 0 {
		w.mu.Lock()
		w.last = time.Now()
		w.mu.Unlock()
	}
	return n, err
}

func (w *idleTimeoutReader) stop() {
	w.once.Do(func() { close(w.done) })
}

// fetchBodyWithRetry is the shared retry loop for the manifest and checksum
// fetches: each attempt gets its own UPDATE_CHECK_TIMEOUT_SECS budget.
func fetchBodyWithRetry(ctx context.Context, label string, delays []time.Duration, fn func(context.Context) ([]byte, error)) ([]byte, error) {
	var body []byte
	err := retryUpdate(ctx, label, delays, func(ctx context.Context) error {
		attemptCtx, cancel := context.WithTimeout(ctx, updateCheckTimeout())
		defer cancel()
		b, err := fn(attemptCtx)
		if err != nil {
			return err
		}
		body = b
		return nil
	})
	return body, err
}

// downloadAsset fetches the release asset into partPath, resuming with HTTP
// Range across attempts. The digest is still verified by the caller over the
// complete file, so a resumed download gets no trust it did not earn.
func downloadAsset(ctx context.Context, client *http.Client, assetURL, partPath string) error {
	return retryUpdate(ctx, "binary asset", downloadRetryDelays, func(ctx context.Context) error {
		return downloadAssetAttempt(ctx, client, assetURL, partPath)
	})
}

func downloadAssetAttempt(ctx context.Context, client *http.Client, assetURL, partPath string) (err error) {
	offset := int64(0)
	if st, err := os.Stat(partPath); err == nil {
		offset = st.Size()
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat part file: %w", err)
	}

	attemptCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := client.Do(req)
	if err != nil {
		return classifyTransportError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	appendMode := false
	switch {
	case resp.StatusCode == http.StatusPartialContent && offset > 0:
		// F-10: a 206 must answer the exact range we asked for; a server that
		// answers a different start offset (or no Content-Range at all) would
		// append the wrong bytes. Drop the part file and retry from zero.
		if !contentRangeMatches(resp.Header.Get("Content-Range"), offset) {
			_ = os.Truncate(partPath, 0)
			return retryable(fmt.Errorf("resume range mismatch: Content-Range %q does not start at byte %d", resp.Header.Get("Content-Range"), offset))
		}
		appendMode = true
	case resp.StatusCode == http.StatusOK:
		offset = 0
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable:
		// The part file no longer matches the asset (a new release, a
		// truncated write). Drop it and let the retry start clean.
		_ = os.Truncate(partPath, 0)
		return retryable(&assetStatusError{status: resp.StatusCode})
	default:
		err := &assetStatusError{status: resp.StatusCode}
		if statusIsTransient(resp.StatusCode) {
			return retryable(err)
		}
		return err
	}

	flags := os.O_WRONLY | os.O_CREATE
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return fmt.Errorf("open part file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close part file: %w", cerr)
		}
	}()

	total := int64(-1)
	if resp.ContentLength >= 0 {
		total = resp.ContentLength
		if appendMode {
			total += offset
		}
	}
	start := time.Now()
	written := offset
	reader := newIdleTimeoutReader(resp.Body, updateIdleTimeout(), cancel)
	defer reader.stop()

	buf := make([]byte, 64<<10)
	remaining := int64(updateAssetLimit) - offset
	if remaining < 0 {
		remaining = 0
	}
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			if int64(n) > remaining {
				n = int(remaining)
			}
			if n > 0 {
				if _, werr := f.Write(buf[:n]); werr != nil {
					return fmt.Errorf("write part file: %w", werr)
				}
				written += int64(n)
				remaining -= int64(n)
			}
			if time.Since(start) >= updateProgressInterval {
				printDownloadProgress(written, total)
				start = time.Now()
			}
			if remaining == 0 {
				return nil
			}
		}
		if errors.Is(readErr, io.EOF) {
			if total >= 0 && written < total {
				return retryable(fmt.Errorf("download truncated at %d of %d bytes", written, total))
			}
			return nil
		}
		if readErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return retryable(readErr)
		}
	}
}

// importAssetDigest hashes what an asset would install, not the bytes on the
// wire: for an archive that is the extracted executable, matching what
// PerformSelfUpdate verifies. A raw binary is hashed as-is. A recognised but
// unparsable archive is an error, never a silent raw fallback.
func importAssetDigest(path, assetName string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	binaryBytes, err := extractExecutableBytes(data, assetName)
	if err != nil {
		return "", err
	}
	return ComputeSHA256(binaryBytes), nil
}

// printDownloadProgress writes to stderr only when it is a terminal, so a
// dashboard or auto-update run does not grow a progress log.
func printDownloadProgress(done, total int64) {
	fi, err := os.Stderr.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return
	}
	if total > 0 {
		fmt.Fprintf(os.Stderr, "downloaded %.1f MB / %.1f MB\n", float64(done)/(1<<20), float64(total)/(1<<20))
		return
	}
	fmt.Fprintf(os.Stderr, "downloaded %.1f MB\n", float64(done)/(1<<20))
}

// contentRangeMatches reports whether a 206 Content-Range header
// ("bytes start-end/total") starts exactly at offset (F-10).
func contentRangeMatches(header string, offset int64) bool {
	header = strings.TrimSpace(header)
	if len(header) < len("bytes ") || !strings.EqualFold(header[:len("bytes ")], "bytes ") {
		return false
	}
	spec := strings.TrimSpace(header[len("bytes "):])
	if i := strings.IndexByte(spec, '/'); i >= 0 {
		spec = spec[:i]
	}
	startStr, _, ok := strings.Cut(spec, "-")
	if !ok {
		return false
	}
	start, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
	return err == nil && start == offset
}
