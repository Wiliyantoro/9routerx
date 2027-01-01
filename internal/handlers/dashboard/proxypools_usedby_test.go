package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The 409 from DELETE names who pins the pool: the connection (with provider)
// and the provider strategy, so "in use" tells the operator what to unbind.
func TestDeleteProxyPool409NamesPins(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	router := setupTestRouter(repo)

	post := func(path string, body map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	rec := post("/api/proxy-pools", map[string]any{"name": "Office", "proxyUrl": "http://127.0.0.1:7890"})
	if rec.Code != http.StatusOK {
		t.Fatalf("create pool = %d: %s", rec.Code, rec.Body.String())
	}
	var pool map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &pool)
	poolID := pool["id"].(string)

	rec = post("/api/connections", map[string]any{
		"provider": "openai", "authType": "apikey", "name": "Night Shift", "apiKey": "sk-test-409", "proxyPoolId": poolID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("create connection = %d: %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/proxy-pools/"+poolID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete pinned pool = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Night Shift") || !strings.Contains(body, "openai") {
		t.Fatalf("409 does not name the connection/provider: %s", body)
	}
	var out struct {
		Bound  int    `json:"boundConnectionCount"`
		Error  string `json:"error"`
		UsedBy struct {
			Connections []struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Provider string `json:"provider"`
			} `json:"connections"`
			Providers []string `json:"providers"`
		} `json:"usedBy"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode 409: %v (%s)", err, body)
	}
	if out.Bound != 1 || len(out.UsedBy.Connections) != 1 || out.UsedBy.Connections[0].Name != "Night Shift" || out.UsedBy.Connections[0].Provider != "openai" {
		t.Fatalf("usedBy = %+v (bound %d), want one connection Night Shift/openai", out.UsedBy, out.Bound)
	}
	if !strings.Contains(out.Error, "Night Shift") {
		t.Fatalf("error message = %q, want it to name the connection", out.Error)
	}

	// GET includeUsage exposes the same usedBy block.
	req = httptest.NewRequest(http.MethodGet, "/api/proxy-pools?includeUsage=true", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var list struct {
		ProxyPools []map[string]any `json:"proxyPools"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.ProxyPools) != 1 {
		t.Fatalf("pools = %d, want 1", len(list.ProxyPools))
	}
	if _, ok := list.ProxyPools[0]["usedBy"]; !ok {
		t.Fatalf("includeUsage pool has no usedBy: %v", list.ProxyPools[0])
	}
}

// A connection bound through the ordered multi-pool list (proxyPoolIds) pins
// every pool in the list; the delete guard used to miss that binding entirely.
func TestDeleteProxyPool409BoundsMultiPoolBinding(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	router := setupTestRouter(repo)

	post := func(path string, body map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	var ids []string
	for _, name := range []string{"A", "B"} {
		rec := post("/api/proxy-pools", map[string]any{"name": name, "proxyUrl": "http://127.0.0.1:7891"})
		if rec.Code != http.StatusOK {
			t.Fatalf("create pool %s = %d: %s", name, rec.Code, rec.Body.String())
		}
		var p map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &p)
		ids = append(ids, p["id"].(string))
	}
	rec := post("/api/connections", map[string]any{
		"provider": "openai", "authType": "apikey", "name": "Multi Bound", "apiKey": "sk-test-multi",
		"providerSpecificData": map[string]any{"proxyPoolIds": ids},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("create connection = %d: %s", rec.Code, rec.Body.String())
	}

	for _, id := range ids {
		req := httptest.NewRequest(http.MethodDelete, "/api/proxy-pools/"+id, nil)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusConflict {
			t.Fatalf("delete multi-bound pool %s = %d, want 409: %s", id, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "Multi Bound") {
			t.Fatalf("409 for multi-bound pool does not name the connection: %s", rec.Body.String())
		}
	}
}
