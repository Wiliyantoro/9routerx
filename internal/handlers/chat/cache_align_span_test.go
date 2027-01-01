// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	"strings"
	"testing"
)

// TestCacheAlignToolsPreservesHTMLAndPrettyFormatting covers bodies that
// encoding/json would re-escape or reformat when re-marshalled.
func TestCacheAlignToolsPreservesHTMLAndPrettyFormatting(t *testing.T) {
	body := []byte("{\n" +
		"  \"model\": \"m\",\n" +
		"  \"messages\": [{\"role\":\"user\",\"content\":\"<query>\"}],\n" +
		"  \"tools\": [\n" +
		"    {\"type\":\"function\",\"function\":{\"name\":\"zeta\",\"description\":\"<z>\"}},\n" +
		"    {\"type\":\"function\",\"function\":{\"name\":\"alpha\",\"description\":\"<a>\"}}\n" +
		"  ]\n" +
		"}\n")

	aligned, changed := CacheAlignTools(body)
	if !changed {
		t.Fatal("CacheAlignTools reported no change for a pretty-printed unsorted tools array")
	}
	if !bytes.Contains(aligned, []byte(`"<query>"`)) {
		t.Fatalf("message HTML characters were escaped: %s", aligned)
	}
	if !bytes.Contains(aligned, []byte(`"description":"<z>"`)) {
		t.Fatalf("tool HTML characters were escaped: %s", aligned)
	}
	if !bytes.Contains(aligned, []byte(`"messages": [{"role":"user","content":"<query>"}],`)) {
		t.Fatalf("non-tools formatting was rewritten: %s", aligned)
	}
	got := toolNames(t, aligned)
	if len(got) != 2 || got[0] != "alpha" || got[1] != "zeta" {
		t.Fatalf("tool order = %v, want [alpha zeta]", got)
	}
	if !strings.HasPrefix(string(aligned), "{\n  \"model\": \"m\",\n") {
		t.Fatalf("leading formatting was rewritten: %s", aligned)
	}
	if !strings.HasSuffix(string(aligned), "\n}\n") {
		t.Fatalf("trailing formatting was rewritten: %s", aligned)
	}
}
