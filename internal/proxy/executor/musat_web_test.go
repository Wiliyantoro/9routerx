// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"strings"
	"testing"
)

// TestParseMusatCookie pins the cookie normalizer: a full DevTools line yields
// the known pairs in a stable order and reports completeness; a bare value is
// treated as hatch_sess and is incomplete (device auth cookie missing).
func TestParseMusatCookie(t *testing.T) {
	t.Run("full line with both required cookies is complete", func(t *testing.T) {
		got, complete := parseMusatCookie("hatch_native_auth_device=dev123; hatch_sess=sess456; other=x")
		if !complete {
			t.Error("both required cookies present, want complete")
		}
		if !strings.Contains(got, "hatch_sess=sess456") || !strings.Contains(got, "hatch_native_auth_device=dev123") {
			t.Errorf("cookie = %q, missing a required pair", got)
		}
		if strings.Contains(got, "other=x") {
			t.Errorf("unknown cookie leaked into the header: %q", got)
		}
	})

	t.Run("bare value is hatch_sess and incomplete", func(t *testing.T) {
		got, complete := parseMusatCookie("rawtoken")
		if complete {
			t.Error("a bare value cannot be complete without the device cookie")
		}
		if got != "hatch_sess=rawtoken" {
			t.Errorf("cookie = %q, want hatch_sess=rawtoken", got)
		}
	})

	t.Run("empty is empty and incomplete", func(t *testing.T) {
		got, complete := parseMusatCookie("   ")
		if got != "" || complete {
			t.Errorf("got %q complete=%v, want empty/incomplete", got, complete)
		}
	})
}

// TestMergeMusatCookies pins Set-Cookie rotation: an existing name is updated in
// place, a new name is appended, and order of the original is preserved.
func TestMergeMusatCookies(t *testing.T) {
	got := mergeMusatCookies(
		"hatch_sess=old; hatch_native_auth_device=dev",
		[]string{"hatch_sess=new; Path=/; HttpOnly", "hatch_vml=extra; Path=/"},
	)
	if !strings.Contains(got, "hatch_sess=new") {
		t.Errorf("rotated cookie not applied: %q", got)
	}
	if strings.Contains(got, "hatch_sess=old") {
		t.Errorf("old value survived: %q", got)
	}
	if !strings.Contains(got, "hatch_native_auth_device=dev") {
		t.Errorf("untouched cookie lost: %q", got)
	}
	if !strings.Contains(got, "hatch_vml=extra") {
		t.Errorf("new cookie not appended: %q", got)
	}
	// Original order preserved: hatch_sess before hatch_native_auth_device.
	if strings.Index(got, "hatch_sess") > strings.Index(got, "hatch_native_auth_device") {
		t.Errorf("order not preserved: %q", got)
	}
}
