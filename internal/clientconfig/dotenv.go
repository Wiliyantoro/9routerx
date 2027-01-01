// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"fmt"
	"strings"
)

// Dotenv is a flat KEY="value" list with no tables, so an edit here is one
// line: replace the key's line, append it, or remove it. Every other byte of
// the file is copied verbatim, the same splice-only contract the other three
// formats keep.

// patchDotenv applies one edit to a dotenv document.
func patchDotenv(src []byte, e Edit) ([]byte, error) {
	if len(e.KeyPath) != 1 {
		return nil, fmt.Errorf("%w: dotenv addresses one flat key", ErrKeyNotFound)
	}
	key := e.KeyPath[0]
	start, end, found := dotenvLine(src, key)
	if e.Delete {
		if !found {
			return nil, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
		}
		out := splice(src, start, end, nil)
		if out == nil {
			return nil, fmt.Errorf("%w: invalid span for %q", ErrInternalInconsistency, key)
		}
		if _, _, still := dotenvLine(out, key); still {
			return nil, fmt.Errorf("%w: %q survived the delete", ErrInternalInconsistency, key)
		}
		return out, nil
	}
	if e.ValueJSON != "" {
		return nil, fmt.Errorf("%w: dotenv values are plain strings", ErrUnsupportedStructure)
	}
	lit := key + "=" + dotenvQuote(e.Value)
	if found {
		term := lineTerminator(src[start:end])
		out := splice(src, start, end, []byte(lit+term))
		if out == nil {
			return nil, fmt.Errorf("%w: invalid span for %q", ErrInternalInconsistency, key)
		}
		if s, en, ok := dotenvLine(out, key); !ok || strings.TrimSpace(string(out[s:en])) != lit {
			return nil, fmt.Errorf("%w: %q did not read back", ErrInternalInconsistency, key)
		}
		return out, nil
	}
	if !e.CreateIfMissing {
		return nil, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
	}
	out := make([]byte, 0, len(src)+len(lit)+2)
	out = append(out, src...)
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, []byte(newlineFor(src))...)
	}
	out = append(out, []byte(lit+newlineFor(src))...)
	return out, nil
}

// dotenvLine finds the line assigning key. A line whose left side is not
// exactly the key (a comment, another variable) is skipped.
func dotenvLine(src []byte, key string) (start, end int, found bool) {
	for start = 0; start < len(src); {
		end = lineEnd(src, start)
		line := strings.TrimSpace(string(src[start:end]))
		if k, _, ok := strings.Cut(line, "="); ok && strings.TrimSpace(k) == key {
			return start, end, true
		}
		start = end
	}
	return 0, 0, false
}

// lineTerminator returns the line ending a line slice ends with, if any.
func lineTerminator(line []byte) string {
	if len(line) == 0 || line[len(line)-1] != '\n' {
		return ""
	}
	if len(line) >= 2 && line[len(line)-2] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// dotenvQuote renders a value the way the clients' own writers do: always
// double-quoted, with the two characters a dotenv reader treats specially
// escaped.
func dotenvQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
