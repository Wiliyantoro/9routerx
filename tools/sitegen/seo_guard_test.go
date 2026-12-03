// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"fmt"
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

// TestFreeCountClaimsMatchCatalogSource pins S-1: the generated metadata and hero
// carry free counts derived from freemodels.go, and none of the old literals
// survive in the generator source. Expected numbers are computed from the same
// source (not hardcoded) so a catalog change moves the guard with it.
func TestFreeCountClaimsMatchCatalogSource(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "providers", "freemodels.go"))
	if err != nil {
		t.Fatalf("read freemodels.go: %v", err)
	}
	wantModels, wantProviders, wantKeyless := parseFreeCatalogCounts(src)
	if wantModels == 0 || wantProviders == 0 {
		t.Fatalf("parsed zero free counts from source: %d/%d", wantModels, wantProviders)
	}

	// No stale literal may remain in the generator sources.
	for _, path := range []string{"template.go", "seo.go"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, stale := range []string{"227 free models", "248 free models", "248</strong>", "29</strong> free-tier", "35 providers"} {
			if strings.Contains(string(b), stale) {
				t.Errorf("%s still contains stale literal %q", path, stale)
			}
		}
	}

	// The derived helpers return the source counts.
	if got := gatewayDescription(); !strings.Contains(got, fmt.Sprintf("%d free models", wantModels)) {
		t.Errorf("gatewayDescription() lacks derived free count: %q", got)
	}
	if got := providersDescription(); !strings.Contains(got, fmt.Sprintf("%d free models across %d providers", wantModels, wantProviders)) {
		t.Errorf("providersDescription() lacks derived counts: %q", got)
	}

	// A rendered homepage with populated stats carries the derived numbers in
	// the hero free-tier copy (the landing page, index.html — not readme.html).
	root := t.TempDir()
	assets := filepath.Join(root, "site")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"style.css": "body{}", "tg.html": "tg", "logo-9routerx-128.png": "logo", "llms.txt": "# x\n"} {
		if err := os.WriteFile(filepath.Join(assets, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	readme := filepath.Join(root, "README.md")
	if err := os.WriteFile(readme, []byte("# 9RouterX\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	stats := heroStats{Providers: 394, FreeModels: wantModels, FreeProviders: wantProviders, Keyless: wantKeyless, TokenSavings: "20-40%"}
	if err := generate(readme, assets, out, "yanstd888/9routerx", stats); err != nil {
		t.Fatalf("generate: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	// Strip tags then collapse whitespace (the <strong> wrappers leave doubled
	// spaces), require the derived numbers, reject the old literals.
	stripped := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(string(b), " ")
	stripped = strings.Join(strings.Fields(stripped), " ")
	for _, want := range []string{fmt.Sprintf("%d free models", wantModels), fmt.Sprintf("%d free-tier providers", wantProviders)} {
		if !strings.Contains(stripped, want) {
			t.Errorf("rendered homepage missing %q", want)
		}
	}
	if strings.Contains(stripped, "227 free models") || strings.Contains(stripped, "248") {
		t.Error("rendered homepage still carries a stale free-model literal")
	}
}
