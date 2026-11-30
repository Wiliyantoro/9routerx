// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestReadmeCliAndContributors pins the two hand-written README blocks D-1/D-2:
// a logo table with locally shipped images (no hotlink) and a Contributors
// section ahead of Star History, using contrib.rocks in the decolua pattern.
func TestReadmeCliAndContributors(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	start := strings.Index(s, "## Supported AI Coding Clients")
	if start < 0 {
		t.Fatal("Supported AI Coding Clients section missing")
	}
	rest := s[start+len("## Supported AI Coding Clients"):]
	end := strings.Index(rest, "\n### ")
	if end < 0 {
		t.Fatal("CLI example section missing")
	}
	cli := rest[:end]
	imgs := regexp.MustCompile(`<img\s+src="([^"]+)"[^>]*>`).FindAllStringSubmatch(cli, -1)
	if len(imgs) != 28 {
		t.Fatalf("CLI table has %d images, want 28 current client entries", len(imgs))
	}
	for _, m := range imgs {
		src := m[1]
		if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
			t.Errorf("CLI logo is hotlinked: %s", src)
		}
		if _, err := os.Stat("../../" + src); err != nil {
			t.Errorf("CLI logo path %s does not exist: %v", src, err)
		}
		if !regexp.MustCompile(`width="[1-9][0-9]*"`).MatchString(m[0]) || !regexp.MustCompile(`height="[1-9][0-9]*"`).MatchString(m[0]) {
			t.Errorf("CLI logo %s needs explicit width and height", src)
		}

	}
	contrib := strings.Index(s, "## Contributors")
	star := strings.Index(s, "## Star History")
	if contrib < 0 || star < 0 || contrib > star {
		t.Fatalf("Contributors (%d) must precede Star History (%d)", contrib, star)
	}
	if !strings.Contains(s, "contrib.rocks/image?repo=yanstd888/9routerx") {
		t.Error("Contributors section missing contrib.rocks image")
	}
	// No emoji in the new heading: the task warns an emoji slug breaks nav anchors.
	if strings.Contains(s, "## 🛠️ Supported CLI Tools") {
		t.Error("emoji heading from upstream was copied verbatim")
	}
}
