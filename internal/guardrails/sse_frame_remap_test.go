// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package guardrails

import (
	"reflect"
	"testing"
)

func TestRemapPlacesReplacementOnce(t *testing.T) {
	cases := []struct {
		name     string
		original string
		masked   string
		spans    []int
		want     []string
	}{
		{
			name:     "change at a frame boundary",
			original: "abcdef",
			masked:   "abcXef",
			spans:    []int{3, 3},
			// The change starts at offset 3, which is the second frame's first
			// byte, so the first frame is untouched.
			want: []string{"abc", "Xef"},
		},
		{
			name:     "trailing insertion",
			original: "abc",
			masked:   "abcX",
			spans:    []int{3},
			want:     []string{"abcX"},
		},
		{
			name:     "zero-length frame at the boundary",
			original: "abcdef",
			masked:   "abcXef",
			spans:    []int{3, 0, 3},
			want:     []string{"abc", "", "Xef"},
		},
		{
			name:     "separate matches stay in their own frames",
			original: "secret {\"cmd\":\"secret\"}",
			masked:   "[REDACTED] {\"cmd\":\"[REDACTED]\"}",
			spans:    []int{7, 16},
			want:     []string{"[REDACTED] ", "{\"cmd\":\"[REDACTED]\"}"},
		},
		{
			name:     "change inside a later frame",
			original: "abcdef",
			masked:   "abcXef",
			spans:    []int{2, 2, 2},
			want:     []string{"ab", "cX", "ef"},
		},
		{
			name:     "insertion at the start",
			original: "abcdef",
			masked:   "Xabcdef",
			spans:    []int{3, 3},
			want:     []string{"Xabc", "def"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := remap(tc.original, tc.masked, tc.spans)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("remap(%q, %q, %v) = %#v, want %#v", tc.original, tc.masked, tc.spans, got, tc.want)
			}
		})
	}
}
