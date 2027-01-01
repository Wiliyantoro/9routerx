// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

func TestContainsProviderModelCommandcodeGoatFeedUpdates(t *testing.T) {
	resetCommandcodeGoatFeed()
	t.Cleanup(resetCommandcodeGoatFeed)
	t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "true")
	setSnapshot := func(models ...string) {
		commandcodeGoatFeed.mu.Lock()
		commandcodeGoatFeed.started = true
		commandcodeGoatFeed.snapshot = &commandcodeGoatSnapshot{models: models}
		commandcodeGoatFeed.mu.Unlock()
	}

	setSnapshot("feed-model-one")
	if !ContainsProviderModel("commandcode-goat", "feed-model-one") {
		t.Fatal("current feed model not found")
	}

	setSnapshot("feed-model-two")
	if ContainsProviderModel("commandcode-goat", "feed-model-one") {
		t.Error("stale feed model still cached as present")
	}
	if !ContainsProviderModel("commandcode-goat", "feed-model-two") {
		t.Error("replacement feed model not found")
	}
}

func TestProviderModelsNoDuplicateIDs(t *testing.T) {
	for provider, models := range ProviderModels {
		seen := make(map[string]bool, len(models))
		for _, id := range models {
			if seen[id] {
				t.Errorf("provider %q lists model %q more than once", provider, id)
			}
			seen[id] = true
		}
	}
}
