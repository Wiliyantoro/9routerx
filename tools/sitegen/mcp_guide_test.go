// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"os"
	"sort"
	"strings"
	"testing"
)

// TestMcpGuide enumerates all 14 tools from the source dispatch table and
// requires each one to be documented in wiki/mcp.md. The guide must describe
// the code, not a remembered list.
func TestMcpGuide(t *testing.T) {
	src, err := os.ReadFile("../../internal/mcpserver/tools.go")
	if err != nil {
		t.Fatal(err)
	}
	re := strings.Split(string(src), "switch name {")
	if len(re) < 2 {
		t.Fatal("tool dispatch table not found")
	}
	block := re[1]
	if i := strings.Index(block, "\n\t}"); i >= 0 {
		block = block[:i]
	}
	tools := []string{}
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, `case "`) {
			end := strings.Index(line[6:], `"`)
			if end > 0 {
				tools = append(tools, line[6:6+end])
			}
		}
	}
	sort.Strings(tools)
	if len(tools) != 14 {
		t.Fatalf("parsed %d tools from source, want 14", len(tools))
	}
	doc, err := os.ReadFile("../../wiki/mcp.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if !strings.Contains(string(doc), tool) {
			t.Errorf("wiki/mcp.md missing tool %q", tool)
		}
	}
	for _, phrase := range []string{"ROUTERX_MCP_TOKEN", "X-MCP-Token", "/api/mcp", "tools/list", "tools/call"} {
		if !strings.Contains(string(doc), phrase) {
			t.Errorf("wiki/mcp.md missing %q", phrase)
		}
	}
	if _, err := os.Stat("../../site/llms.txt"); err != nil {
		t.Fatal(err)
	}
	llms, err := os.ReadFile("../../site/llms.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(llms), "mcp") {
		t.Error("site/llms.txt does not reference the MCP guide")
	}
}
