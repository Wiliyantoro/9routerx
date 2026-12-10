// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"fmt"
	"net/http"
	"strings"
)

// imageGuardDefaultAllowlist is the set of image types the strict upstreams
// (JetBrains, Cerebras) accept by default. Anything outside it is dropped with
// a clear error rather than dispatched to be rejected as "unsupported image".
var imageGuardDefaultAllowlist = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// guardImage checks that data's real type (from its magic bytes, never the
// caller's declared extension) is in the allowlist. It returns the sniffed MIME
// and nil on success, or "" and an error naming what was found.
//
// http.DetectContentType decides from the leading bytes, so a file renamed
// .png but carrying AVIF/TIFF/BMP/HEIC magic is caught here before dispatch.
func guardImage(data []byte, allowlist []string) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("image is empty")
	}
	if allowlist == nil {
		allowlist = imageGuardDefaultAllowlist
	}
	sniffed := http.DetectContentType(data)
	// DetectContentType appends parameters like "; charset=..." only for text;
	// for images it is a bare type, but trim defensively.
	if i := strings.IndexByte(sniffed, ';'); i >= 0 {
		sniffed = strings.TrimSpace(sniffed[:i])
	}
	for _, allowed := range allowlist {
		if sniffed == allowed {
			return sniffed, nil
		}
	}
	return sniffed, fmt.Errorf("unsupported image type %q (allowed: %s)", sniffed, strings.Join(allowlist, ", "))
}
