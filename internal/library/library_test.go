// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/clientconfig"
)

func testStore(t *testing.T) (*Store, string) {
	t.Helper()
	home := t.TempDir()
	// crush and opencode honour $XDG_CONFIG_HOME, which the CI runner sets:
	// pin it under the temp home so no other test's file leaks in.
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	return Open(Path(home)), home
}

// TestLibraryDefaultsToOff pins the default: no definitions file means no
// definitions, and Inject touches nothing at all.
func TestLibraryDefaultsToOff(t *testing.T) {
	store, home := testStore(t)
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 0 {
		t.Fatalf("All() = %d definitions on a fresh store, want 0", len(all))
	}
	adapters, err := clientconfig.ResolveAll([]string{"crush", "opencode"})
	if err != nil {
		t.Fatal(err)
	}
	results, err := store.Inject(adapters, clientconfig.Options{
		Home: home, BaseURL: "http://127.0.0.1:20128", APIKey: "sk-lib", Model: "m1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Errorf("Inject with no definitions ran %d adapters, want 0", len(results))
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "crush", "crush.json")); !os.IsNotExist(err) {
		t.Errorf("Inject with no definitions created a client config (stat err = %v)", err)
	}
}

// TestOneDefinitionReachesEveryAdapter is the whole point: the definition is
// written once, and each client's own config carries it afterwards. It is read
// back from disk through a freshly opened store, not from memory.
func TestOneDefinitionReachesEveryAdapter(t *testing.T) {
	store, home := testStore(t)
	want := Server{
		Name:    "files",
		Command: "npx",
		Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/work"},
		Env:     map[string]string{"TOKEN": "s3cret"},
	}
	if err := store.Put(want); err != nil {
		t.Fatal(err)
	}
	store = Open(Path(home))
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("All() = %d definitions, want 1", len(all))
	}
	if all[0].Name != want.Name || all[0].Command != want.Command || len(all[0].Args) != len(want.Args) || all[0].Env["TOKEN"] != "s3cret" {
		t.Errorf("round trip = %+v, want %+v", all[0], want)
	}
	adapters, err := clientconfig.ResolveAll([]string{"crush", "opencode"})
	if err != nil {
		t.Fatal(err)
	}
	opts := clientconfig.Options{Home: home, BaseURL: "http://127.0.0.1:20128", APIKey: "sk-lib", Model: "m1"}
	results, err := store.Inject(adapters, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != len(adapters) {
		t.Fatalf("Inject ran %d adapters, want %d", len(results), len(adapters))
	}
	for _, a := range adapters {
		paths, err := a.Paths(opts)
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(paths.Files[0].Path)
		if err != nil {
			t.Fatalf("%s: read target: %v", a.ID(), err)
		}
		for _, needle := range []string{"files", "npx", "server-filesystem", "s3cret"} {
			if !strings.Contains(string(b), needle) {
				t.Errorf("%s: config missing %q:\n%s", a.ID(), needle, b)
			}
		}
	}
}

// TestPutReplacesByNameAndRemove pins the store's editing rules: a name is one
// entry (a second Put replaces it), and Remove deletes only that one.
func TestPutReplacesByNameAndRemove(t *testing.T) {
	store, _ := testStore(t)
	if err := store.Put(Server{Name: "a", Command: "one"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Server{Name: "b", Command: "two"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(Server{Name: "a", Command: "three"}); err != nil {
		t.Fatal(err)
	}
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("All() = %d definitions, want 2", len(all))
	}
	if all[0].Name != "a" || all[0].Command != "three" {
		t.Errorf("Put did not replace in place: %+v", all[0])
	}
	if err := store.Remove("a"); err != nil {
		t.Fatal(err)
	}
	all, err = store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Name != "b" {
		t.Errorf("after Remove(a) = %+v, want only b", all)
	}
}

// TestPutRejectsIncompleteDefinitions: a name or command that would write an
// unusable client entry is refused before the file changes.
func TestPutRejectsIncompleteDefinitions(t *testing.T) {
	store, _ := testStore(t)
	for _, srv := range []Server{
		{Command: "npx"},
		{Name: "x"},
		{Name: " x ", Command: "npx"},
	} {
		if err := store.Put(srv); err == nil {
			t.Errorf("Put(%+v) succeeded, want an error", srv)
		}
	}
	all, err := store.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 0 {
		t.Errorf("rejected definitions were written: %+v", all)
	}
}
