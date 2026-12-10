// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import "testing"

// maxSponsorSlots is the owner's cap: SUPERTOKEN plus three claimable slots.
const maxSponsorSlots = 4

// TestSponsorshipSlots pins the sponsorship catalog contract:
//   - at most maxSponsorSlots entries in the Sponsorship category
//   - every placeholder (empty ServiceKinds) carries a Contact handle
//   - supertoken is a real, connectable LLM provider
func TestSponsorshipSlots(t *testing.T) {
	var sponsors []ProviderMeta
	for _, meta := range ProviderRegistry {
		if meta.Category == CategorySponsorship {
			sponsors = append(sponsors, meta)
		}
	}
	if len(sponsors) == 0 {
		t.Fatal("no Sponsorship providers registered")
	}
	if len(sponsors) > maxSponsorSlots {
		t.Fatalf("Sponsorship has %d entries, cap is %d (SUPERTOKEN + 3 slots)", len(sponsors), maxSponsorSlots)
	}
	for _, s := range sponsors {
		if len(s.ServiceKinds) == 0 {
			// A placeholder slot: not connectable, must say how to claim it.
			if s.Contact == "" {
				t.Errorf("placeholder %q has no Contact handle", s.ID)
			}
			if s.AuthType != "sponsor" {
				t.Errorf("placeholder %q authType = %q, want sponsor", s.ID, s.AuthType)
			}
			continue
		}
		// A connectable sponsor (supertoken): must be an LLM lane.
		if !containsStr(s.ServiceKinds, "llm") {
			t.Errorf("%q is connectable but has no llm service kind: %v", s.ID, s.ServiceKinds)
		}
	}
	// The real sponsor must exist and be connectable.
	st, ok := ProviderRegistry["supertoken"]
	if !ok {
		t.Fatal("supertoken provider is not registered")
	}
	if st.Category != CategorySponsorship {
		t.Errorf("supertoken category = %q, want sponsorship", st.Category)
	}
	if !containsStr(st.ServiceKinds, "llm") {
		t.Errorf("supertoken must serve llm, got %v", st.ServiceKinds)
	}
}

// TestSponsorshipCategoryInOrder pins the owner's placement: Sponsorship
// renders immediately before OAuth.
func TestSponsorshipCategoryInOrder(t *testing.T) {
	idx := -1
	for i, c := range CategoryOrder {
		if c == CategorySponsorship {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("Sponsorship missing from CategoryOrder")
	}
	if idx+1 >= len(CategoryOrder) || CategoryOrder[idx+1] != CategoryOAuth {
		t.Errorf("Sponsorship must sit immediately before OAuth, order = %v", CategoryOrder)
	}
	if got := GetCategoryLabel(CategorySponsorship); got != "Sponsorship" {
		t.Errorf("label = %q, want Sponsorship", got)
	}
}

func containsStr(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
