// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"testing"
)

// TestTechArticleSchema pins the TechArticle JSON-LD the wiki pages now carry:
// parseable, correct @type, canonical url, named author.
func TestTechArticleSchema(t *testing.T) {
	p := &page{Slug: "providers", Title: "Providers & Models", Description: "All providers."}
	raw := techArticleSchema(p)
	if len(raw) == 0 {
		t.Fatal("empty tech article schema")
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["@type"] != "TechArticle" {
		t.Errorf("@type = %v, want TechArticle", doc["@type"])
	}
	if doc["headline"] != "Providers & Models" {
		t.Errorf("headline = %v", doc["headline"])
	}
	wantURL := siteBaseURL + "providers.html"
	if doc["url"] != wantURL {
		t.Errorf("url = %v, want %s", doc["url"], wantURL)
	}
	if doc["datePublished"] == "" || doc["datePublished"] == nil {
		t.Error("datePublished missing")
	}
	author, _ := doc["author"].(map[string]any)
	if author == nil || author["@type"] != "Person" {
		t.Errorf("author = %v, want Person", doc["author"])
	}
}

// TestFAQPageFromMarkdown pins the FAQPage built from the wiki FAQ markdown:
// each "## N. Question" plus its paragraph becomes one Q/A.
func TestFAQPageFromMarkdown(t *testing.T) {
	md := "# FAQ\n\nintro\n\n## 1. What is 9RouterX?\nA Go LLM gateway.\n\n## 2. Is it free?\nThe software is MIT.\n"
	raw := faqPageFromMarkdown(md)
	if len(raw) == 0 {
		t.Fatal("empty faq page")
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if doc["@type"] != "FAQPage" {
		t.Errorf("@type = %v, want FAQPage", doc["@type"])
	}
	entities, _ := doc["mainEntity"].([]any)
	if len(entities) != 2 {
		t.Fatalf("mainEntity = %d, want 2", len(entities))
	}
	first, _ := entities[0].(map[string]any)
	if first["name"] != "What is 9RouterX?" {
		t.Errorf("first question = %v", first["name"])
	}
}

// TestFAQPageFromMarkdownEmpty ensures a non-FAQ page yields no FAQPage.
func TestFAQPageFromMarkdownEmpty(t *testing.T) {
	if raw := faqPageFromMarkdown("# Providers\n\nNo numbered entries here.\n"); raw != nil {
		t.Errorf("expected nil FAQPage for a page with no ## N. entries, got %s", raw)
	}
}
