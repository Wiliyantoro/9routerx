// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The Settings page now exposes operator settings that previously only existed
// in the settings blob. This pins the save/read round trip the new cards rely
// on and the numeric boundary the handler enforces for the new number fields.
func TestHandleUpdateSettings_UIGapSettingsRoundTrip(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	put := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	body := `{
		"providerMaxConcurrency": 24,
		"providerMaxQueue": 200,
		"quotaWaitEnabled": true,
		"quotaWaitMaxSeconds": 90,
		"contextWindowFallbackEnabled": true,
		"weightedCredentialScheduling": true,
		"comboStickyRoundRobinLimit": 3,
		"seatAttemptBudgetMs": 1500,
		"reversibleCompaction": true,
		"statuslineEnabled": true,
		"allowPrivateProviderURLs": true,
		"uptimeKumaEnabled": true,
		"uptimeKumaPushUrl": "https://kuma.example/push/abc",
		"uptimeKumaInterval": 120,
		"autoUpdate": true,
		"updateCheckEnabled": false,
		"hiddenModels": "[\"gpt-4o*\",\"*preview\"]"
	}`
	if rec := put(body); rec.Code != http.StatusOK {
		t.Fatalf("save settings: status = %d: %s", rec.Code, rec.Body.String())
	}

	s, err := repo.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if s.ProviderMaxConcurrency != 24 || s.ProviderMaxQueue != 200 {
		t.Errorf("admission bounds = %d/%d, want 24/200", s.ProviderMaxConcurrency, s.ProviderMaxQueue)
	}
	if !s.QuotaWaitEnabled || s.QuotaWaitMaxSeconds != 90 {
		t.Errorf("quota wait = %v/%d, want true/90", s.QuotaWaitEnabled, s.QuotaWaitMaxSeconds)
	}
	if !s.ContextWindowFallbackEnabled {
		t.Error("contextWindowFallbackEnabled did not persist")
	}
	if !s.WeightedCredentialScheduling {
		t.Error("weightedCredentialScheduling did not persist")
	}
	if s.ComboStickyRoundRobinLimit != 3 {
		t.Errorf("comboStickyRoundRobinLimit = %d, want 3", s.ComboStickyRoundRobinLimit)
	}
	if s.SeatAttemptBudgetMs != 1500 {
		t.Errorf("seatAttemptBudgetMs = %d, want 1500", s.SeatAttemptBudgetMs)
	}
	if !s.ReversibleCompaction {
		t.Error("reversibleCompaction did not persist")
	}
	if !s.StatuslineEnabled {
		t.Error("statuslineEnabled did not persist")
	}
	if !s.AllowPrivateProviderURLs {
		t.Error("allowPrivateProviderURLs did not persist")
	}
	if !s.UptimeKumaEnabled || s.UptimeKumaPushURL != "https://kuma.example/push/abc" || s.UptimeKumaInterval != 120 {
		t.Errorf("uptime kuma = %v/%q/%d", s.UptimeKumaEnabled, s.UptimeKumaPushURL, s.UptimeKumaInterval)
	}
	if !s.AutoUpdate || s.UpdateCheckEnabled {
		t.Errorf("update switches = autoUpdate %v updateCheckEnabled %v, want true/false", s.AutoUpdate, s.UpdateCheckEnabled)
	}
	if s.HiddenModels != `["gpt-4o*","*preview"]` {
		t.Errorf("hiddenModels = %q", s.HiddenModels)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("GET /api/settings is not JSON: %v", err)
	}
	for _, key := range []string{
		"providerMaxConcurrency", "providerMaxQueue", "quotaWaitEnabled", "quotaWaitMaxSeconds",
		"contextWindowFallbackEnabled", "weightedCredentialScheduling", "comboStickyRoundRobinLimit",
		"seatAttemptBudgetMs", "reversibleCompaction", "statuslineEnabled", "allowPrivateProviderURLs",
		"uptimeKumaEnabled", "uptimeKumaPushUrl", "uptimeKumaInterval", "autoUpdate", "updateCheckEnabled",
		"hiddenModels",
	} {
		if _, ok := got[key]; !ok {
			t.Errorf("GET /api/settings dropped %s", key)
		}
	}

	// The new number fields are validated at the boundary like the older ones.
	if rec := put(`{"providerMaxConcurrency":"lots"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("string providerMaxConcurrency = %d, want 400", rec.Code)
	}
	if rec := put(`{"uptimeKumaInterval":"60"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("string uptimeKumaInterval = %d, want 400", rec.Code)
	}
	if rec := put(`{"seatAttemptBudgetMs":"1500"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("string seatAttemptBudgetMs = %d, want 400", rec.Code)
	}
}

// The header-overrides modal saves through PUT /api/providers/{id}/overrides.
// Saving headers must not wipe a seat budget set for that provider, and the
// budget is editable through the same route (seatBudgetMs).
func TestProviderOverridesSeatBudgetSurvivesHeaderSaves(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	put := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/providers/openai/overrides", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	get := func() map[string]any {
		req := httptest.NewRequest(http.MethodGet, "/api/providers/openai/overrides", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET overrides = %d: %s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("GET overrides is not JSON: %v", err)
		}
		return out
	}

	// 1. Headers first, then the seat budget through its own save.
	if rec := put(`{"headers":{"X-Test":"1"}}`); rec.Code != http.StatusOK {
		t.Fatalf("save headers = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := put(`{"seatBudgetMs":1500}`); rec.Code != http.StatusOK {
		t.Fatalf("save seat budget = %d: %s", rec.Code, rec.Body.String())
	}
	got := get()
	if got["seatBudgetMs"] != float64(1500) {
		t.Fatalf("seatBudgetMs = %v, want 1500", got["seatBudgetMs"])
	}
	if h, _ := got["headers"].(map[string]any); h["X-Test"] != "1" {
		t.Fatalf("headers = %v, want X-Test kept", got["headers"])
	}

	// 2. A headers-only save keeps the budget (the data-loss bug).
	if rec := put(`{"headers":{"X-Test":"2"}}`); rec.Code != http.StatusOK {
		t.Fatalf("re-save headers = %d: %s", rec.Code, rec.Body.String())
	}
	got = get()
	if got["seatBudgetMs"] != float64(1500) {
		t.Fatalf("after headers-only save seatBudgetMs = %v, want 1500", got["seatBudgetMs"])
	}
	if h, _ := got["headers"].(map[string]any); h["X-Test"] != "2" {
		t.Fatalf("headers = %v, want X-Test=2", got["headers"])
	}
	ov, err := repo.GetProviderOverride("openai")
	if err != nil || ov == nil || ov.SeatBudgetMs != 1500 {
		t.Fatalf("repo override = %+v, err = %v, want SeatBudgetMs 1500", ov, err)
	}

	// 3. Clearing the headers keeps the budget too.
	if rec := put(`{"headers":{}}`); rec.Code != http.StatusOK {
		t.Fatalf("clear headers = %d: %s", rec.Code, rec.Body.String())
	}
	got = get()
	if got["seatBudgetMs"] != float64(1500) {
		t.Fatalf("after clearing headers seatBudgetMs = %v, want 1500", got["seatBudgetMs"])
	}
	if h, _ := got["headers"].(map[string]any); len(h) != 0 {
		t.Fatalf("headers = %v, want cleared", got["headers"])
	}

	// 4. Zero clears the budget; with no headers left the entry is gone.
	if rec := put(`{"seatBudgetMs":0}`); rec.Code != http.StatusOK {
		t.Fatalf("clear budget = %d: %s", rec.Code, rec.Body.String())
	}
	ov, err = repo.GetProviderOverride("openai")
	if err != nil || ov != nil {
		t.Fatalf("override = %+v (err %v), want nil after clearing both fields", ov, err)
	}

	// 5. A negative budget is refused, not stored.
	if rec := put(`{"seatBudgetMs":-5}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative seatBudgetMs = %d, want 400", rec.Code)
	}
}

// Weighted credential scheduling (B8) reads data.scheduleWeight from the
// connection blob. The Edit Connection modal can now set it, so the update
// handler must accept it, clear it on null, and list it back.
func TestHandleUpdateConnection_ScheduleWeight(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	const connID = "conn-schedule-weight"
	if err := repo.CreateProviderConnectionFull(connID, "openai", "apikey", "Node", nil,
		`{"apiKey":"sk-test"}`); err != nil {
		t.Fatalf("create connection: %v", err)
	}
	put := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/connections/"+connID, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := put(`{"scheduleWeight":3}`); rec.Code != http.StatusOK {
		t.Fatalf("set scheduleWeight = %d: %s", rec.Code, rec.Body.String())
	}
	data := readConnectionData(t, repo, connID)
	if data["scheduleWeight"] != float64(3) {
		t.Fatalf("stored scheduleWeight = %v, want 3", data["scheduleWeight"])
	}
	if data["apiKey"] != "sk-test" {
		t.Fatalf("apiKey must survive the weight edit, got %v", data["apiKey"])
	}

	// The listing carries the weight so the modal can seed the field.
	req := httptest.NewRequest(http.MethodGet, "/api/connections", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("GET /api/connections is not JSON: %v", err)
	}
	found := false
	for _, c := range list {
		if c["id"] == connID {
			found = true
			if c["scheduleWeight"] != float64(3) {
				t.Fatalf("listed scheduleWeight = %v, want 3", c["scheduleWeight"])
			}
		}
	}
	if !found {
		t.Fatalf("connection %s missing from listing", connID)
	}

	// Zero is a legitimate weight (exclude from rotation), not "unset".
	if rec := put(`{"scheduleWeight":0}`); rec.Code != http.StatusOK {
		t.Fatalf("set scheduleWeight 0 = %d: %s", rec.Code, rec.Body.String())
	}
	data = readConnectionData(t, repo, connID)
	if data["scheduleWeight"] != float64(0) {
		t.Fatalf("stored scheduleWeight = %v, want 0", data["scheduleWeight"])
	}

	// Null clears the weight back to egalitarian.
	if rec := put(`{"scheduleWeight":null}`); rec.Code != http.StatusOK {
		t.Fatalf("clear scheduleWeight = %d: %s", rec.Code, rec.Body.String())
	}
	data = readConnectionData(t, repo, connID)
	if _, ok := data["scheduleWeight"]; ok {
		t.Fatalf("scheduleWeight should be cleared, got %v", data["scheduleWeight"])
	}

	// Negative and fractional weights are refused.
	if rec := put(`{"scheduleWeight":-1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative scheduleWeight = %d, want 400", rec.Code)
	}
	if rec := put(`{"scheduleWeight":1.5}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("fractional scheduleWeight = %d, want 400", rec.Code)
	}
	if rec := put(`{"scheduleWeight":"heavy"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("string scheduleWeight = %d, want 400", rec.Code)
	}
}
