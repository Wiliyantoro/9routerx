// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import "testing"

// TestPatchTOMLBoolean pins the boolean write path. The TOML parser reports no
// byte range for a boolean value, so scanTOML recovers it from the key; without
// that, a set could not be read back and a delete removed the wrong line.
func TestPatchTOMLBoolean(t *testing.T) {
	src := []byte("[a]\nb = true\nc = 1\n")

	out, err := Patch(src, FormatTOML, []Edit{{KeyPath: []string{"a", "b"}, ValueJSON: "false"}})
	if err != nil {
		t.Fatalf("replace boolean: %v", err)
	}
	if want := "[a]\nb = false\nc = 1\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	out, err = Patch(src, FormatTOML, []Edit{{KeyPath: []string{"a", "b"}, Delete: true}})
	if err != nil {
		t.Fatalf("delete boolean: %v", err)
	}
	if want := "[a]\nc = 1\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	out, err = Patch(nil, FormatTOML, []Edit{{KeyPath: []string{"x", "y"}, ValueJSON: "true", CreateIfMissing: true}})
	if err != nil {
		t.Fatalf("create boolean: %v", err)
	}
	if want := "[x]\ny = true\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}

	// A comment after the value is not part of the range.
	out, err = Patch([]byte("a = true # note\n"), FormatTOML, []Edit{{KeyPath: []string{"a"}, ValueJSON: "false"}})
	if err != nil {
		t.Fatalf("replace with comment: %v", err)
	}
	if want := "a = false # note\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
