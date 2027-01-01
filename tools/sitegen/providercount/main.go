// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/yanstd888/9routerx/internal/mcpserver"
	"github.com/yanstd888/9routerx/internal/providers"
)

// counts is the machine-readable provider-count claim. The five categories are
// ClassifyProvider's dashboard categories over the upstream KnownProviders map.
type counts struct {
	Total           int `json:"total"`
	APIKey          int `json:"apikey"`
	OAuth           int `json:"oauth"`
	FreeTier        int `json:"freeTier"`
	Free            int `json:"free"`
	WebCookie       int `json:"webCookie"`
	Sponsorship     int `json:"sponsorship"`
	FreeModels      int `json:"freeModels"`
	FreeProviders   int `json:"freeProviders"`
	Keyless         int `json:"keyless"`
	BuildTargets    int `json:"buildTargets"`
	MCPTools        int `json:"mcpTools"`
	ComboStrategies int `json:"comboStrategies"`
}

// collect derives every number from the upstream provider configurations through
// the same ClassifyProvider the dashboard uses. Counting the map directly avoids
// a second list of provider ids drifting away from the code.
func collect() counts {
	var c counts
	for id := range providers.KnownProviders {
		category, _, _ := providers.ClassifyProvider(id)
		switch category {
		case providers.CategoryAPIKey:
			c.APIKey++
		case providers.CategoryOAuth:
			c.OAuth++
		case providers.CategoryFreeTier:
			c.FreeTier++
		case providers.CategoryFree:
			c.Free++
		case providers.CategoryWebCookie:
			c.WebCookie++
		case providers.CategorySponsorship:
			c.Sponsorship++
		}
		c.Total++
	}
	// Free-model counts come from the same freemodels.go catalog the dashboard and
	// site render, so every generated number traces to one source.
	c.FreeModels, c.FreeProviders, c.Keyless = freeCatalogCounts()
	c.BuildTargets = buildTargetCount()
	c.MCPTools = mcpserver.ToolCount()
	c.ComboStrategies = comboStrategyCount()

	return c
}

var markerPattern = regexp.MustCompile(`<!-- GEN:PROVIDERCOUNT(?:\s+([A-Za-z]+))? -->(.*?)<!-- /GEN -->`)

func (c counts) value(key string) (string, bool) {
	switch strings.TrimSpace(key) {
	case "", "total":
		return strconv.Itoa(c.Total), true
	case "apikey":
		return strconv.Itoa(c.APIKey), true
	case "oauth":
		return strconv.Itoa(c.OAuth), true
	case "freeTier":
		return strconv.Itoa(c.FreeTier), true
	case "free":
		return strconv.Itoa(c.Free), true
	case "freeAll":
		// The docs' "free" line folds both free categories together, matching
		// the dashboard's single Free section.
		return strconv.Itoa(c.FreeTier + c.Free), true
	case "webCookie":
		return strconv.Itoa(c.WebCookie), true
	case "sponsorship":
		return strconv.Itoa(c.Sponsorship), true
	case "freeModels":
		return strconv.Itoa(c.FreeModels), true
	case "freeProviders":
		return strconv.Itoa(c.FreeProviders), true
	case "keyless":
		return strconv.Itoa(c.Keyless), true
	case "buildTargets":
		return strconv.Itoa(c.BuildTargets), true
	case "mcpTools":
		return strconv.Itoa(c.MCPTools), true
	case "comboStrategies":
		return strconv.Itoa(c.ComboStrategies), true
	}
	return "", false
}

// replaceMarkers fills the generated spans in place. The opening comment names
// which field a span renders, so one regenerator can serve prose, tables and the
// hero line without a per-file template map.
func replaceMarkers(src string, c counts, extra map[string]string) (string, error) {
	var failure error
	out := markerPattern.ReplaceAllStringFunc(src, func(match string) string {
		parts := markerPattern.FindStringSubmatch(match)
		value, ok := c.value(parts[1])
		if !ok {
			value, ok = extra[strings.TrimSpace(parts[1])]
		}
		if !ok {
			failure = fmt.Errorf("unknown provider-count marker field %q", parts[1])
			return match
		}
		return "<!-- GEN:PROVIDERCOUNT" + optionalField(parts[1]) + " -->" +
			value + "<!-- /GEN -->"
	})
	return out, failure
}

func optionalField(field string) string {
	if field == "" {
		return ""
	}
	return " " + field
}

func generatedDocs() []string {
	docs := []string{
		"README.md",
		"CITATION.cff",
	}
	for _, pattern := range []string{"docs/diagrams/*.svg", "wiki/*.md", "docs/i18n/*/README.md"} {
		matches, _ := filepath.Glob(pattern)
		docs = append(docs, matches...)
	}
	return docs
}

func writeDocs(c counts, extra map[string]string) error {
	competitors := loadCompetitorData()
	for _, path := range generatedDocs() {
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		updated, err := replaceMarkers(string(raw), c, extra)
		if err != nil {
			return fmt.Errorf("update %s: %w", path, err)
		}
		updated, err = replaceCompetitorMarkers(updated, competitors)
		if err != nil {
			return fmt.Errorf("update %s: %w", path, err)
		}
		if updated == string(raw) {
			continue
		}
		if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return writeLLMsTxt(c)
}

// llmsClaim is one numeric claim in site/llms.txt. The file is plain text for
// models, so it cannot carry HTML markers without polluting the published text;
// the generator rewrites the claim instead.
var llmsClaims = []struct {
	re     *regexp.Regexp
	render func(counts) string
}{
	{
		regexp.MustCompile(`routes across \d+ providers \(\d+ API key, \d+ OAuth, \d+ free, \d+ web cookie\)`),
		func(c counts) string {
			return fmt.Sprintf("routes across %d providers (%d API key, %d OAuth, %d free, %d web cookie)",
				c.Total, c.APIKey, c.OAuth, c.FreeTier+c.Free, c.WebCookie)
		},
	},
	{
		regexp.MustCompile(`catalogs \d+ free models across \d+ providers`),
		func(c counts) string {
			return fmt.Sprintf("catalogs %d free models across %d providers", c.FreeModels, c.FreeProviders)
		},
	},
	{
		regexp.MustCompile(`including \d+ models classified as keyless`),
		func(c counts) string { return fmt.Sprintf("including %d models classified as keyless", c.Keyless) },
	},
	{
		regexp.MustCompile(`\(\d+ platforms\)`),
		func(c counts) string { return fmt.Sprintf("(%d platforms)", c.BuildTargets) },
	},
}

func renderLLMsTxt(src string, c counts) string {
	for _, claim := range llmsClaims {
		src = claim.re.ReplaceAllString(src, claim.render(c))
	}
	return src
}

func writeLLMsTxt(c counts) error {
	const path = "site/llms.txt"
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	updated := renderLLMsTxt(string(raw), c)
	if updated == string(raw) {
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func main() {
	write := flag.Bool("write", false, "regenerate marked docs and catalog claim numbers")
	flag.Parse()
	c := collect()
	if *write {
		if err := writeDocs(c, map[string]string{"version": readVersion()}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := json.NewEncoder(os.Stdout).Encode(c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// readRepoFile reads the first path that exists. Production runs from the repo
// root; package tests run from tools/sitegen/providercount.
func readRepoFile(paths ...string) []byte {
	var lastErr error
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil {
			return data
		}
		lastErr = err
	}
	panic(fmt.Sprintf("read %v: %v", paths, lastErr))
}

func readVersion() string {
	return strings.TrimSpace(string(readRepoFile("VERSION", "../../VERSION", "../../../VERSION")))
}

// buildTargetCount counts the cross-compile targets in the Makefile, the same
// list the release artifacts are built from.
func buildTargetCount() int {
	body := string(readRepoFile("Makefile", "../../Makefile", "../../../Makefile"))
	match := regexp.MustCompile(`(?m)^CROSS_TARGETS\s*:?=\s*(.+)$`).FindStringSubmatch(body)
	if match == nil {
		panic("CROSS_TARGETS not found in Makefile")
	}
	return len(strings.Fields(match[1]))
}

// comboStrategyCount counts the dashboard's combo strategy options. The array
// includes "inherit", which is an option rather than a routing strategy, but it
// is what the UI and the published "combo strategies" claim enumerate.
func comboStrategyCount() int {
	body := string(readRepoFile(
		"web/src/components/combos/types.ts",
		"../../web/src/components/combos/types.ts",
		"../../../web/src/components/combos/types.ts",
	))
	block := regexp.MustCompile(`(?s)COMBO_STRATEGIES[^=]*=\s*\[(.*?)\]\s*as const`).FindStringSubmatch(body)
	if block == nil {
		panic("COMBO_STRATEGIES not found in web/src/components/combos/types.ts")
	}
	return strings.Count(block[1], "{ value:")
}

// freeCatalogCounts derives (models, providers, keyless) from the live free
// catalog, matching what the dashboard and site display.
func freeCatalogCounts() (models, providerCount, keyless int) {
	seen := map[string]struct{}{}
	for _, e := range providers.FreeCatalogEntries() {
		models++
		seen[e.Provider] = struct{}{}
		if e.Regime == "keyless" {
			keyless++
		}
	}
	return models, len(seen), keyless
}
