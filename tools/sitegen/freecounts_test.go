// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"9routerx/proxy/internal/providers"
)

// TestFreeCatalogClaimsMatchSource pins free-model counts and README directory
// sum against the compiled Go catalog source.
func TestFreeCatalogClaimsMatchSource(t *testing.T) {
	src, err := os.ReadFile("../../internal/providers/freemodels.go")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`\{"[^\"]+",\s*"[^\"]+",\s*(regime[A-Za-z]+)`).FindAllStringSubmatch(string(src), -1)
	if len(rows) == 0 {
		t.Fatal("no free model rows parsed")
	}
	keyless := 0
	providersSeen := map[string]bool{}
	for _, row := range rows {
		if row[1] == "regimeKeyless" {
			keyless++
		}
	}
	for _, row := range regexp.MustCompile(`\{"([^\"]+)",\s*"[^\"]+",\s*regime`).FindAllStringSubmatch(string(src), -1) {
		providersSeen[row[1]] = true
	}
	counts := providers.FreeCatalogModelCounts()
	var sourceTotal int
	for _, count := range counts {
		sourceTotal += count
	}
	if sourceTotal != len(rows) {
		t.Fatalf("source count map = %d, rows = %d", sourceTotal, len(rows))
	}
	wantModels, wantKeyless, wantProviders := strconv.Itoa(sourceTotal), strconv.Itoa(keyless), strconv.Itoa(len(providersSeen))
	for _, path := range []string{"../../README.md", "../../wiki/index.md", "../../wiki/providers.md"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !regexp.MustCompile(wantModels + `( static)? free models`).MatchString(s) {
			t.Errorf("%s stale model count", path)
		}
		if !regexp.MustCompile(wantKeyless + `\s+keyless`).MatchString(s) {
			t.Errorf("%s stale keyless count", path)
		}
		if !strings.Contains(s, wantProviders+" providers") {
			t.Errorf("%s stale provider count", path)
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	start := strings.Index(text, "### Complete Free Provider Directory")
	end := strings.Index(text[start:], "\n## ")
	if start < 0 || end < 0 {
		t.Fatal("README free directory missing")
	}
	var directoryTotal int
	for _, line := range strings.Split(text[start:start+end], "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) < 4 {
			continue
		}
		count, err := strconv.Atoi(strings.TrimSpace(cols[2]))
		if err != nil {
			t.Fatalf("parse %q: %v", line, err)
		}
		directoryTotal += count
	}
	if directoryTotal != sourceTotal {
		t.Errorf("README directory sums to %d, source catalog has %d", directoryTotal, sourceTotal)
	}
}
