// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	json "encoding/json/v2"
	"testing"
)

// TestCustomModelThinkingFormat pins TH-1: the row keeps the operator's
// explicit thinking format, while a legacy non-boolean caps value (the
// "thinkingFormat":"effort" rows the sanitizeCaps comment documents) still
// decodes without crashing and leaves the field empty.
func TestCustomModelThinkingFormat(t *testing.T) {
	t.Run("explicit thinkingFormat is read", func(t *testing.T) {
		var cm CustomModel
		raw := `{"providerAlias":"acme","id":"m1","type":"llm","name":"M1","caps":{"reasoning":true},"thinkingFormat":"openai"}`
		if err := json.Unmarshal([]byte(raw), &cm); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if cm.ThinkingFormat != "openai" {
			t.Errorf("ThinkingFormat = %q, want openai", cm.ThinkingFormat)
		}
		if !cm.Caps["reasoning"] {
			t.Errorf("caps lost: %v", cm.Caps)
		}
	})

	t.Run("legacy caps thinkingFormat does not crash and leaves the field empty", func(t *testing.T) {
		var cm CustomModel
		raw := `{"providerAlias":"acme","id":"m2","type":"llm","name":"M2","caps":{"thinkingFormat":"effort","reasoning":true},"contextWindow":1000}`
		if err := json.Unmarshal([]byte(raw), &cm); err != nil {
			t.Fatalf("legacy row must not fail: %v", err)
		}
		if cm.ThinkingFormat != "" {
			t.Errorf("ThinkingFormat = %q, want empty (legacy value lives in caps, not the field)", cm.ThinkingFormat)
		}
		if cm.ContextWindow != 1000 {
			t.Errorf("contextWindow = %d, want 1000 (must survive a non-boolean caps value)", cm.ContextWindow)
		}
		if !cm.Caps["reasoning"] {
			t.Errorf("boolean caps must survive: %v", cm.Caps)
		}
	})
}
