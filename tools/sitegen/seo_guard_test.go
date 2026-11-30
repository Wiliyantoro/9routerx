// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestSeoClaimsAndCanonical pins G-1/G-3: no stale provider count survives in
// the generated metadata, the README page canonical points at readme.html (not
// the homepage), wiki pages canonicalise to their own slug, JSON-LD parses,
// and the sitemap carries every published page including the MCP guide.
func TestSeoClaimsAndCanonical(t *testing.T) {
	for _, path := range []string{"seo.go", "template.go"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "155 providers") || strings.Contains(string(b), "248 free models") {
			t.Errorf("%s still carries a stale provider/model claim", path)
		}
	}
	b, err := os.ReadFile("template.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "9routerx/readme.html") {
		t.Error("readme template canonical/og:url not scoped to readme.html")
	}
	b, err = os.ReadFile("wiki_template.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), ".Page.Slug }}.html") {
		t.Error("wiki template canonical not per-slug")
	}

	root := t.TempDir()
	assets := filepath.Join(root, "site")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]string{
		"style.css":             "body{}",
		"tg.html":               `<a href="https://t.me/aiclub_id">tg</a>`,
		"logo-9routerx-128.png": "logo",
		"llms.txt":              "# 9RouterX\n",
	}
	for name, body := range fixtures {
		if err := os.WriteFile(filepath.Join(assets, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wiki := filepath.Join(root, "wiki")
	if err := os.MkdirAll(wiki, 0o755); err != nil {
		t.Fatal(err)
	}
	wikiPages := map[string]string{
		"api.md":       "---\ntitle: API\norder: 2\n---\n# API\nbody",
		"providers.md": "---\ntitle: Providers\norder: 3\n---\n# Providers\nbody",
		"mcp.md":       "---\ntitle: MCP\norder: 4\n---\n# MCP\nbody",
	}
	for name, body := range wikiPages {
		if err := os.WriteFile(filepath.Join(wiki, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	readme := filepath.Join(root, "README.md")
	if err := os.WriteFile(readme, []byte("# 9RouterX\n\nA gateway.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	if err := generate(readme, assets, out, "yanstd888/9routerx", heroStats{}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	if err := generateWiki(wiki, out, "yanstd888/9routerx"); err != nil {
		t.Fatalf("generateWiki: %v", err)
	}
	if err := writeCrawlFiles(out, time.Now()); err != nil {
		t.Fatalf("writeCrawlFiles: %v", err)
	}
	for _, page := range []string{"readme.html", "providers.html", "api.html", "mcp.html"} {
		b, err := os.ReadFile(filepath.Join(out, page))
		if err != nil {
			t.Fatalf("%s missing: %v", page, err)
		}
		want := "https://yanstd888.github.io/9routerx/" + page
		if !strings.Contains(string(b), want) {
			t.Errorf("%s canonical/og:url does not point at %s", page, want)
		}
		for _, m := range regexp.MustCompile(`<script type="application/ld\+json">([\s\S]*?)</script>`).FindAllStringSubmatch(string(b), -1) {
			if !json.Valid([]byte(m[1])) {
				t.Errorf("%s has invalid JSON-LD", page)
			}
		}
	}
	sitemap, err := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"providers.html", "api.html", "mcp.html"} {
		if !strings.Contains(string(sitemap), page) {
			t.Errorf("sitemap missing %s", page)
		}
	}
}
