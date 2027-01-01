// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMCPServersReachTheClientsThatCarryThem pins the library injection: one
// definition list in Options is written by each adapter into its own MCP
// section, and Reset takes it out again. The definition is the same for both
// clients; only the file each keeps it in differs.
func TestMCPServersReachTheClientsThatCarryThem(t *testing.T) {
	servers := []MCPServer{{
		Name:    "files",
		Command: "npx",
		Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/work"},
		Env:     map[string]string{"TOKEN": "s3cret"},
	}}
	for _, tool := range []string{"crush", "opencode"} {
		t.Run(tool, func(t *testing.T) {
			home := t.TempDir()
			// xdgConfigHome honours $XDG_CONFIG_HOME, which the CI runner has
			// set: pin it under the temp home or the test reads another test's
			// leftover file.
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
			a, err := Resolve(tool)
			if err != nil {
				t.Fatal(err)
			}
			opts := Options{
				Home: home, BaseURL: "http://127.0.0.1:20128", APIKey: "sk-mcp", Model: "m1",
				MCPServers: servers,
			}
			paths, err := a.Paths(opts)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := a.Apply(opts); err != nil {
				t.Fatalf("apply: %v", err)
			}
			b, err := os.ReadFile(paths.Files[0].Path)
			if err != nil {
				t.Fatalf("read target: %v", err)
			}
			wantName := "files"
			if tool == "crush" {
				wantName = "9router-files"
			}
			for _, want := range []string{wantName, "npx", "server-filesystem", "s3cret"} {
				if !strings.Contains(string(b), want) {
					t.Errorf("%s: config missing %q:\n%s", tool, want, b)
				}
			}
			if _, err := a.Reset(opts); err != nil {
				t.Fatalf("reset: %v", err)
			}
			b, err = os.ReadFile(paths.Files[0].Path)
			if err != nil {
				t.Fatalf("read after reset: %v", err)
			}
			if strings.Contains(string(b), "server-filesystem") {
				t.Errorf("%s: reset left the MCP server behind:\n%s", tool, b)
			}
		})
	}
}

// TestMCPServersEmptyChangesNothing is the default-off pin: without a
// definition the adapters write exactly what they wrote before, no MCP section.
func TestMCPServersEmptyChangesNothing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	a, err := Resolve("crush")
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{Home: home, BaseURL: "http://127.0.0.1:20128", APIKey: "sk-mcp", Model: "m1"}
	paths, err := a.Paths(opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Apply(opts); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(paths.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"mcp"`) {
		t.Errorf("no definitions, but an MCP section was written:\n%s", b)
	}
}
