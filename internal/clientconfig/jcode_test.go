// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"os"
	"strings"
	"testing"
)

// jcode keeps its provider profile in ~/.jcode/config.toml and the credential
// in a dotenv file under the XDG config dir (upstream
// cli-tools/jcode-settings/route.js).
func TestJcodeAdapter(t *testing.T) {
	// jcode's env file honours $XDG_CONFIG_HOME; pinning it to empty keeps the
	// test inside t.TempDir() on runners that export it (it leaked between the
	// two homes otherwise).
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	adapter, err := Resolve("jcode")
	if err != nil {
		t.Fatalf("Resolve(jcode): %v", err)
	}
	paths, err := adapter.Paths(Options{Home: home})
	if err != nil {
		t.Fatalf("Paths: %v", err)
	}
	if len(paths.Files) != 2 {
		t.Fatalf("got %d files, want the config and the provider env", len(paths.Files))
	}
	configFile, envFile := paths.Files[0].Path, paths.Files[1].Path
	writeFixture(t, configFile, "# user comment\nkeep_me = \"yes\"\n[providers.other]\nbase_url = \"http://x\"\n")
	writeFixture(t, envFile, "# my env\nOTHER_KEY=\"keep\"\n")

	opts := Options{Home: home, BaseURL: "http://localhost:20130", APIKey: "sk-test", Model: "m1"}
	if _, err := adapter.Apply(opts); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	got := readFixture(t, configFile)
	for _, want := range []string{"keep_me", "providers.other", "providers.xrouter",
		"openai-compatible", "http://localhost:20130/v1", "bearer",
		"JCODE_9ROUTER_API_KEY", "provider-xrouter.env", "requires_api_key = true", "default_model", "m1"} {
		if !strings.Contains(got, want) {
			t.Errorf("config lost %q:\n%s", want, got)
		}
	}

	got = readFixture(t, envFile)
	for _, want := range []string{"OTHER_KEY", "keep", "JCODE_9ROUTER_API_KEY", `"sk-test"`} {
		if !strings.Contains(got, want) {
			t.Errorf("env lost %q:\n%s", want, got)
		}
	}

	if res, err := adapter.Apply(opts); err != nil || res.Changed {
		t.Errorf("second Apply: changed=%v err=%v, want a no-op", res.Changed, err)
	}

	if _, err := adapter.Reset(opts); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	got = readFixture(t, configFile)
	if strings.Contains(got, "providers.xrouter") || strings.Contains(got, "sk-test") {
		t.Errorf("Reset left our provider behind:\n%s", got)
	}
	if !strings.Contains(got, "providers.other") || !strings.Contains(got, "keep_me") {
		t.Errorf("Reset dropped the user's keys:\n%s", got)
	}
	got = readFixture(t, envFile)
	if strings.Contains(got, "JCODE_9ROUTER_API_KEY") {
		t.Errorf("Reset left the credential behind:\n%s", got)
	}
	if !strings.Contains(got, "OTHER_KEY") {
		t.Errorf("Reset dropped the user's env var:\n%s", got)
	}

	// A machine where jcode never ran: Apply creates both files, Reset
	// removes them again.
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
	for _, f := range freshPaths.Files {
		if _, err := os.Stat(f.Path); err == nil {
			t.Errorf("%s survived Reset", f.Purpose)
		}
	}
}

// TestPatchDotenv pins the dotenv edit primitive: one flat key is set in place
// or appended, deleted, and every other line is kept byte-for-byte.
func TestPatchDotenv(t *testing.T) {
	src := []byte("# comment\nA=\"1\"\nB=two\n")

	out, err := Patch(src, FormatDotenv, []Edit{{KeyPath: []string{"A"}, Value: "9", CreateIfMissing: true}})
	if err != nil {
		t.Fatalf("set existing: %v", err)
	}
	if want := "# comment\nA=\"9\"\nB=two\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	out, err = Patch(src, FormatDotenv, []Edit{{KeyPath: []string{"C"}, Value: "3", CreateIfMissing: true}})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if want := "# comment\nA=\"1\"\nB=two\nC=\"3\"\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	out, err = Patch(src, FormatDotenv, []Edit{{KeyPath: []string{"A"}, Delete: true}})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if want := "# comment\nB=two\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	if _, err := Patch(src, FormatDotenv, []Edit{{KeyPath: []string{"Z"}, Delete: true}}); err == nil {
		t.Error("deleting a missing key must report ErrKeyNotFound")
	}
	if _, err := Patch(src, FormatDotenv, []Edit{{KeyPath: []string{"Z"}, Value: "x"}}); err == nil {
		t.Error("creating without CreateIfMissing must report ErrKeyNotFound")
	}

	// CRLF files keep their line ending.
	crlf := []byte("A=\"1\"\r\nB=\"2\"\r\n")
	out, err = Patch(crlf, FormatDotenv, []Edit{{KeyPath: []string{"B"}, Value: "x", CreateIfMissing: true}})
	if err != nil {
		t.Fatalf("crlf set: %v", err)
	}
	if want := "A=\"1\"\r\nB=\"x\"\r\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	// A quoted value is escaped, not pasted raw.
	out, err = Patch(nil, FormatDotenv, []Edit{{KeyPath: []string{"K"}, Value: `a"b\c`, CreateIfMissing: true}})
	if err != nil {
		t.Fatalf("quote: %v", err)
	}
	if want := "K=\"a\\\"b\\\\c\"\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
