// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

// TestParseSettings_ComboCapabilityGrouping pins the A8 auto-grouping toggle:
// the key reads through to the field, a missing key leaves the default (false,
// so an existing install keeps provider grouping), and a wrongly typed value
// does not turn it on.
func TestParseSettings_ComboCapabilityGrouping(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "absent key defaults false", raw: `{}`, want: false},
		{name: "explicit true parses", raw: `{"comboCapabilityGrouping": true}`, want: true},
		{name: "explicit false stays false", raw: `{"comboCapabilityGrouping": false}`, want: false},
		{name: "wrongly typed falls back false", raw: `{"comboCapabilityGrouping": "yes"}`, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ok := parseSettings(tt.raw)
			if !ok {
				t.Fatalf("parseSettings(%s) not ok", tt.raw)
			}
			if s.ComboCapabilityGrouping != tt.want {
				t.Fatalf("ComboCapabilityGrouping = %v, want %v", s.ComboCapabilityGrouping, tt.want)
			}
		})
	}
}

// TestGetSettings_ComboCapabilityGroupingRoundTrip pins the stored row reads
// back through the repo path, not just the parser.
func TestGetSettings_ComboCapabilityGroupingRoundTrip(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	r := NewRepo(database)

	if err := r.UpdateSettingsRaw(map[string]any{"comboCapabilityGrouping": true}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	s, err := r.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if !s.ComboCapabilityGrouping {
		t.Fatal("round-trip lost ComboCapabilityGrouping=true")
	}
}
