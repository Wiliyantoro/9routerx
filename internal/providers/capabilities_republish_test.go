// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"testing"
	"unique"
)

func testCapsCached(key string) bool {
	k := unique.Make(key)
	capsCacheMu.RLock()
	_, ok := capsCache[k]
	capsCacheMu.RUnlock()
	return ok
}

// TestUnchangedRepublishKeepsCapabilityCache pins the publication contract the
// dashboard GET depends on: republishing a block that is already registered must
// not reset the process-wide capability and token-limit caches. GET
// /api/models/caps republishes every custom row of a provider on each request,
// so an unconditional invalidation there threw both caches away once per row.
func TestUnchangedRepublishKeepsCapabilityCache(t *testing.T) {
	ClearCustomModelCaps()
	t.Cleanup(ClearCustomModelCaps)

	const (
		provider = "node-republish"
		model    = "republish-model"
	)
	SetCustomModelCaps(provider, model, Capabilities{
		Vision: true, Reasoning: true, ThinkingFormat: "openai",
		ThinkingCanDisable: new(false), ContextWindow: 256000, MaxOutput: 16000,
	})
	// A fresh, equivalent block: the pointers differ, the meaning does not.
	unchanged := Capabilities{
		Vision: true, Reasoning: true, ThinkingFormat: "openai",
		ThinkingCanDisable: new(false), ContextWindow: 256000, MaxOutput: 16000,
	}

	const tokenModel = "republish-token-model"
	tokenKey := unique.Make(tokenModel)
	tokenCached := func() bool {
		tokenLimitsCacheMu.RLock()
		_, ok := tokenLimitsCache[tokenKey]
		tokenLimitsCacheMu.RUnlock()
		return ok
	}
	prime := func() {
		t.Helper()
		GetCapabilitiesForModel(provider, model)
		GetModelTokenLimits(tokenModel)
		if !testCapsCached(provider + "||" + model) {
			t.Fatal("fixture: capability lookup did not populate the cache")
		}
		if !tokenCached() {
			t.Fatal("fixture: token-limit lookup did not populate the cache")
		}
	}

	prime()
	SetCustomModelCaps(provider, model, unchanged)
	if !testCapsCached(provider + "||" + model) {
		t.Error("republishing an unchanged block reset the capability cache")
	}
	if !tokenCached() {
		t.Error("republishing an unchanged block reset the token-limit cache")
	}

	SetCustomModelCaps(provider, model, Capabilities{Vision: false})
	if testCapsCached(provider + "||" + model) {
		t.Error("publishing a changed block left the stale capability cached")
	}
}

// TestUnchangedThinkingFormatKeepsCapabilityCache covers the other half of the
// same GET loop: publishCustomModelCaps republishes the thinking format too,
// and the common row stores none ("" = auto).
func TestUnchangedThinkingFormatKeepsCapabilityCache(t *testing.T) {
	ClearCustomModelCaps()
	t.Cleanup(ClearCustomModelCaps)

	const (
		provider = "node-thinking"
		model    = "thinking-model"
	)
	key := provider + "||" + model
	prime := func() {
		t.Helper()
		GetCapabilitiesForModel(provider, model)
		if !testCapsCached(key) {
			t.Fatal("fixture: capability lookup did not populate the cache")
		}
	}

	// No format stored yet: republishing "" must be a no-op.
	prime()
	SetCustomModelThinkingFormat(provider, model, "")
	if !testCapsCached(key) {
		t.Error("republishing an absent thinking format reset the capability cache")
	}

	SetCustomModelThinkingFormat(provider, model, "openai")
	if testCapsCached(key) {
		t.Error("a changed thinking format left the stale capability cached")
	}

	prime()
	SetCustomModelThinkingFormat(provider, model, "openai")
	if !testCapsCached(key) {
		t.Error("republishing an unchanged thinking format reset the capability cache")
	}
}
