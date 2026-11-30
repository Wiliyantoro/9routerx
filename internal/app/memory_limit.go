// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
)

// ParseMemoryLimit reads 9ROUTERX_GOMEMLIMIT in Go's byte-size syntax. An
// empty value means "leave the runtime default alone"; a positive value is a
// request to cap the heap. Negative and unparsable values are errors so a
// typo cannot silently disable the cap.
func ParseMemoryLimit(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, nil
	}
	// strconv.ParseInt does not accept suffixes, so split trailing unit.
	i := len(s)
	for i > 0 && ((s[i-1] >= 'a' && s[i-1] <= 'z') || (s[i-1] >= 'A' && s[i-1] <= 'Z')) {
		i--
	}
	num, unit := s[:i], strings.ToLower(s[i:])
	n, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, fmt.Errorf("GOMEMLIMIT: %q: %w", raw, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("GOMEMLIMIT: negative value %q", raw)
	}
	mult := float64(1)
	switch unit {
	case "", "b":
	case "kib", "k":
		mult = 1 << 10
	case "mib", "m":
		mult = 1 << 20
	case "gib", "g":
		mult = 1 << 30
	case "tib", "t":
		mult = 1 << 40
	default:
		return 0, fmt.Errorf("GOMEMLIMIT: unknown unit %q", unit)
	}
	bytes := n * mult
	if bytes > float64(^uint64(0)>>1) || bytes < 0 {
		return 0, fmt.Errorf("GOMEMLIMIT: %q overflows int64", raw)
	}
	return int64(bytes), nil
}

// ApplyMemoryLimit installs a soft memory limit only when the operator set
// 9ROUTERX_GOMEMLIMIT. Leaving it unset preserves the historical runtime
// behaviour, which is the safe default for existing installs.
func ApplyMemoryLimit(raw string) error {
	limit, err := ParseMemoryLimit(raw)
	if err != nil || limit == 0 {
		return err
	}
	debug.SetMemoryLimit(limit)
	return nil
}
