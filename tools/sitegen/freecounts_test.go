// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestFreeCatalogClaimsMatchSource pins the hand-maintained free-model counts
// in README/wiki against the shipped catalogue in internal/providers/freemodels.go.
// The provider count itself is generated via GEN:PROVIDERCOUNT markers, but the
// model/provider/keyless trio is hand-written and had drifted to 248/36/24.
func TestFreeCatalogClaimsMatchSource(t *testing.T) {
	src, err := os.ReadFile("../../internal/providers/freemodels.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`\{"[^"]+",\s*"[^"]+",\s*(regime[A-Za-z]+)`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	if len(matches) == 0 {
		t.Fatal("no free model rows parsed")
	}
	keyless := 0
	for _, m := range matches {
		if m[1] == "regimeKeyless" {
			keyless++
		}
	}
	// Count distinct providers among rows.
	reRow := regexp.MustCompile(`\{"([^"]+)",\s*"[^"]+",\s*regime`)
	providers := map[string]bool{}
	for _, m := range reRow.FindAllStringSubmatch(string(src), -1) {
		providers[m[1]] = true
	}
	wantModels := strconv.Itoa(len(matches))
	wantKeyless := strconv.Itoa(keyless)
	wantProviders := strconv.Itoa(len(providers))
	for _, path := range []string{"../../README.md", "../../wiki/index.md", "../../wiki/providers.md"} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		modelsRe := regexp.MustCompile(wantModels + `( static)? free models`)
		if !modelsRe.MatchString(s) {
			t.Errorf("%s does not claim the source model count %s", path, wantModels)
		}
		keylessRe := regexp.MustCompile(wantKeyless + `\s+keyless`)
		if !keylessRe.MatchString(s) {
			t.Errorf("%s does not claim the source keyless count %s", path, wantKeyless)
		}
		if !strings.Contains(s, wantProviders+" providers") {
			t.Errorf("%s does not claim the source provider count %s", path, wantProviders)
		}
	}
}
