// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"os"
	"strings"
	"testing"
)

// smelt keeps a JSON config at ~/.smelt/config.json with the gateway keys at
// the root (upstream cli-tools/smelt-settings/route.js).
func TestSmeltAdapter(t *testing.T) {
	home := t.TempDir()
	adapter, err := Resolve("smelt")
	if err != nil {
		t.Fatalf("Resolve(smelt): %v", err)
	}
	paths, err := adapter.Paths(Options{Home: home})
	if err != nil {
		t.Fatalf("Paths: %v", err)
	}
	file := paths.Files[0].Path
	writeFixture(t, file, "{\n  \"keepMe\": true\n}\n")

	opts := Options{Home: home, BaseURL: "http://localhost:20130", APIKey: "sk-test", Model: "m1"}
	if _, err := adapter.Apply(opts); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	got := readFixture(t, file)
	for _, want := range []string{`"baseUrl"`, "http://localhost:20130/v1", `"apiKey"`, "sk-test", `"model"`, "m1", "keepMe"} {
		if !strings.Contains(got, want) {
			t.Errorf("Apply lost %q:\n%s", want, got)
		}
	}

	if res, err := adapter.Apply(opts); err != nil || res.Changed {
		t.Errorf("second Apply: changed=%v err=%v, want a no-op", res.Changed, err)
	}

	if _, err := adapter.Reset(opts); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	got = readFixture(t, file)
	if !strings.Contains(got, "keepMe") {
		t.Errorf("Reset dropped the user's key:\n%s", got)
	}
	for _, gone := range []string{"baseUrl", "apiKey", "_managedBy"} {
		if strings.Contains(got, gone) {
			t.Errorf("Reset left %q behind:\n%s", gone, got)
		}
	}

	// A file that held nothing but our keys is removed, as upstream does.
	fresh := t.TempDir()
	freshPaths, _ := adapter.Paths(Options{Home: fresh})
	freshOpts := opts
	freshOpts.Home = fresh
	if _, err := adapter.Apply(freshOpts); err != nil {
		t.Fatalf("Apply on fresh home: %v", err)
	}
	if _, err := adapter.Reset(freshOpts); err != nil {
		t.Fatalf("Reset on fresh home: %v", err)
	}
	if _, err := os.Stat(freshPaths.Files[0].Path); err == nil {
		t.Errorf("Reset left an empty config file behind")
	}
}

// forge and codewhale both keep an [openai] table in a TOML config; only the
// directory differs (upstream cli-tools/forge-settings and codewhale-settings).
func TestForgeCodewhaleAdapters(t *testing.T) {
	for _, id := range []string{"forge", "codewhale"} {
		t.Run(id, func(t *testing.T) {
			home := t.TempDir()
			adapter, err := Resolve(id)
			if err != nil {
				t.Fatalf("Resolve(%s): %v", id, err)
			}
			paths, err := adapter.Paths(Options{Home: home})
			if err != nil {
				t.Fatalf("Paths: %v", err)
			}
			file := paths.Files[0].Path
			writeFixture(t, file, "keep_me = \"yes\"\n")

			opts := Options{Home: home, BaseURL: "http://localhost:20130", APIKey: "sk-test", Model: "m1"}
			if _, err := adapter.Apply(opts); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			got := readFixture(t, file)
			for _, want := range []string{"keep_me", "[openai]", "api_key", "sk-test", "base_url", "http://localhost:20130/v1", "model", "m1"} {
				if !strings.Contains(got, want) {
					t.Errorf("Apply lost %q:\n%s", want, got)
				}
			}

			if res, err := adapter.Apply(opts); err != nil || res.Changed {
				t.Errorf("second Apply: changed=%v err=%v, want a no-op", res.Changed, err)
			}

			if _, err := adapter.Reset(opts); err != nil {
				t.Fatalf("Reset: %v", err)
			}
			got = readFixture(t, file)
			if strings.Contains(got, "[openai]") || strings.Contains(got, "sk-test") {
				t.Errorf("Reset left our table behind:\n%s", got)
			}
			if !strings.Contains(got, "keep_me") {
				t.Errorf("Reset dropped the user's key:\n%s", got)
			}

			fresh := t.TempDir()
			freshOpts := opts
			freshOpts.Home = fresh
			if _, err := adapter.Apply(freshOpts); err != nil {
				t.Fatalf("Apply on fresh home: %v", err)
			}
			if _, err := adapter.Reset(freshOpts); err != nil {
				t.Fatalf("Reset on fresh home: %v", err)
			}
			freshPaths, _ := adapter.Paths(Options{Home: fresh})
			if _, err := os.Stat(freshPaths.Files[0].Path); err == nil {
				t.Errorf("Reset left an empty config file behind")
			}
		})
	}
}
