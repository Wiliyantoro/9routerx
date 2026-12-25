package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/yanstd888/9routerx/internal/providers"
)

// This generator appends source-backed rows without inventing quota/TOS claims.
// Existing curated rows remain authoritative for display metadata.
func main() {
	if len(os.Args) != 2 || os.Args[1] != "-write" {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/sitegen/freetier -write")
		os.Exit(2)
	}
	if err := writeFrontend(); err != nil {
		panic(err)
	}
	if err := writeSeed(); err != nil {
		panic(err)
	}
}

func sourceRows() map[string][]string {
	rows := map[string][]string{}
	for _, entry := range providers.FreeCatalogEntries() {
		rows[entry.Provider] = append(rows[entry.Provider], entry.ModelID)
	}
	return rows
}

func writeFrontend() error {
	path := "web/src/lib/freeTierCatalog.ts"
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(b)
	rows := sourceRows()
	var providersToAdd []string
	for provider := range rows {
		if !strings.Contains(s, "providerId: '"+provider+"'") {
			providersToAdd = append(providersToAdd, provider)
		}
	}
	sort.Strings(providersToAdd)
	if len(providersToAdd) == 0 {
		return nil
	}
	insert := strings.LastIndex(s, "\n]\r\n\r\n/**")
	if insert < 0 {
		insert = strings.LastIndex(s, "\n]\n\n/**")
	}
	if insert < 0 {
		return fmt.Errorf("frontend catalog insertion point missing")
	}
	var out strings.Builder
	for _, provider := range providersToAdd {
		out.WriteString("  {\n    provider: '")
		out.WriteString(provider)
		out.WriteString("',\n    poolKey: '")
		out.WriteString(provider)
		out.WriteString("',\n    providerId: '")
		out.WriteString(provider)
		out.WriteString("',\n    models: [")
		for i, model := range rows[provider] {
			if i > 0 {
				out.WriteString(", ")
			}
			out.WriteString("'")
			out.WriteString(strings.ReplaceAll(model, "'", "\\'"))
			out.WriteString("'")
		}
		out.WriteString("],\n    monthlyTokens: 0,\n    freeType: 'recurring-uncapped',\n    tos: 'caution',\n    notes: 'Source-backed free model rows; quota unpublished.',\n    // evidence: source-catalog — internal/providers/freemodels.go\n  },\n")
	}
	s = s[:insert+1] + out.String() + s[insert+1:]
	return os.WriteFile(path, []byte(s), 0o644)
}

func writeSeed() error {
	path := "internal/db/freetier.go"
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(b)
	rows := sourceRows()
	start := strings.Index(s, "var freeTierCatalogSeed = []FreeTierBudget{")
	marker := strings.Index(s[start:], "\n// SeedFreeTierCatalogBudgets")
	if start < 0 || marker < 0 {
		return fmt.Errorf("seed insertion point missing")
	}
	end := start + marker
	close := strings.LastIndex(s[start:end], "}")
	if close < 0 {
		return fmt.Errorf("seed closing brace missing")
	}
	end = start + close
	var out strings.Builder
	out.WriteString("var freeTierCatalogSeed = []FreeTierBudget{\n")
	providersToAdd := make([]string, 0, len(rows))
	for provider := range rows {
		providersToAdd = append(providersToAdd, provider)
	}
	sort.Strings(providersToAdd)
	for _, provider := range providersToAdd {
		fmt.Fprintf(&out, "\t{Provider: %q, MonthlyQuota: 0, ResetDay: 0},\n", provider)
	}
	out.WriteString("}")
	s = s[:start] + out.String() + s[end+1:]
	return os.WriteFile(path, []byte(s), 0o644)
}
