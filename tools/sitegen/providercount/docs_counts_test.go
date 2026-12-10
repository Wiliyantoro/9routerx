// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// markerRe matches the generated provider-count spans in the README:
// <!-- GEN:PROVIDERCOUNT total -->395<!-- /GEN -->.
var markerRe = regexp.MustCompile(`GEN:PROVIDERCOUNT(?:\s+([A-Za-z]+))? -->(\d+)`)

// TestDocsCountsMatchSource is the red-first guard for the "248 vs 227" class of
// drift: a README number that no longer matches the provider registry. It reads
// the generated spans out of README.md and compares each against the live count
// derived from the same registry the dashboard uses.
//
// It is deliberately strict: a number in the README that silently stops matching
// the code is the exact failure this exists to catch, so any mismatch fails.
func TestDocsCountsMatchSource(t *testing.T) {
	// Production runs from the repo root; package tests run from tools/sitegen/providercount.
	var data []byte
	var err error
	for _, rel := range []string{"README.md", "../../README.md", "../../../README.md"} {
		data, err = os.ReadFile(rel)
		if err == nil {
			break
		}
	}
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	c := collect()
	for _, m := range markerRe.FindAllStringSubmatch(string(data), -1) {
		key := m[1]
		if key == "" {
			key = "total"
		}
		got, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatalf("non-numeric marker value %q: %v", m[2], err)
		}
		wantStr, ok := c.value(key)
		if !ok {
			t.Fatalf("unknown provider-count marker field %q", key)
		}
		want, err := strconv.Atoi(wantStr)
		if err != nil {
			t.Fatalf("non-numeric live value %q for %s: %v", wantStr, key, err)
		}
		if got != want {
			t.Errorf("README %s = %d, but the provider registry says %d — regenerate with `go run ./tools/sitegen/providercount -write`", key, got, want)
		}
	}
	// counts.json is the committed snapshot other tooling reads; it must match
	// the live count too, so a stale snapshot cannot be shipped.
	for _, rel := range []string{"../counts.json", "counts.json", "../../tools/sitegen/counts.json"} {
		data, err = os.ReadFile(rel)
		if err == nil {
			break
		}
		data = nil
	}
	if len(data) == 0 {
		t.Skip("counts.json not found (not yet committed)")
	}
	var snap counts
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("parse counts.json: %v", err)
	}
	if snap != c {
		t.Errorf("counts.json = %+v, but the live count is %+v — regenerate with `go run ./tools/sitegen/providercount > tools/sitegen/counts.json`", snap, c)
	}

	// The other surfaces that quote the catalog numbers used to be hand-edited
	// and drifted (llms.txt 394/11, template.go footer 394, npm description
	// 155/28/248). Gate them against the same live count so a stale number
	// cannot ship again.
	checkLLMsTxt(t, c)
	checkTemplateProviders(t, c)
	checkNPMDescription(t)
}

// llmsLineRe captures the catalog sentence in site/llms.txt.
var llmsLineRe = regexp.MustCompile(`routes across (\d+) providers \((\d+) API key, (\d+) OAuth, (\d+) free, (\d+) web cookie\)`)

func readFirst(t *testing.T, rels []string) ([]byte, string) {
	t.Helper()
	var err error
	var data []byte
	for _, rel := range rels {
		data, err = os.ReadFile(rel)
		if err == nil {
			return data, rel
		}
	}
	t.Fatalf("none of %v readable: %v", rels, err)
	return nil, ""
}

func checkLLMsTxt(t *testing.T, c counts) {
	t.Helper()
	data, rel := readFirst(t, []string{"../../site/llms.txt", "../../../site/llms.txt", "site/llms.txt"})
	m := llmsLineRe.FindStringSubmatch(string(data))
	if m == nil {
		t.Fatalf("%s: catalog sentence not found (expected 'routes across N providers (...)')", rel)
	}
	want := map[int]string{
		1: strconv.Itoa(c.Total),
		2: strconv.Itoa(c.APIKey),
		3: strconv.Itoa(c.OAuth),
		4: strconv.Itoa(c.FreeTier + c.Free),
		5: strconv.Itoa(c.WebCookie),
	}
	labels := map[int]string{1: "total", 2: "API key", 3: "OAuth", 4: "free", 5: "web cookie"}
	for idx, w := range want {
		if m[idx] != w {
			t.Errorf("%s: %s = %s, but the provider registry says %s", rel, labels[idx], m[idx], w)
		}
	}
}

func checkTemplateProviders(t *testing.T, c counts) {
	t.Helper()
	data, rel := readFirst(t, []string{"../template.go", "tools/sitegen/template.go"})
	body := string(data)
	live := strconv.Itoa(c.Total)
	for _, stale := range []string{"394 providers", "155 providers", "248 free models"} {
		if strings.Contains(body, stale) {
			t.Errorf("%s: stale catalog number %q (live total is %s)", rel, stale, live)
		}
	}
	if !strings.Contains(body, live+" providers") {
		t.Errorf("%s: missing current catalog number %q providers", rel, live)
	}
}

func checkNPMDescription(t *testing.T) {
	t.Helper()
	data, rel := readFirst(t, []string{"../../.github/workflows/npm-publish.yml", "../../../.github/workflows/npm-publish.yml"})
	body := string(data)
	for _, stale := range []string{"155 providers", "28 OAuth", "248 free models"} {
		if strings.Contains(body, stale) {
			t.Errorf("%s: stale npm description number %q", rel, stale)
		}
	}
}
