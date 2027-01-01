// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// A re-login (re-OAuth / re-key) reaches HandleCreateConnection with the same
// provider+account identity and `replace: true` (or an `allowOverwrite` name
// collision). The existing row is rewritten in place, but the data blob was
// built ONLY from the request payload — the login modal never sends
// `proxyPoolId`, so a connection whose proxy pool was configured earlier came
// back as "none" after every re-login. The stored binding must survive the
// overwrite when the request does not mention a proxy pool.
func TestHandleCreateConnection_ReLoginPreservesProxyPool(t *testing.T) {
	setup := func(t *testing.T) (*db.Repo, http.Handler, string) {
		t.Helper()
		repo, cleanup := setupTestDB(t)
		t.Cleanup(cleanup)
		// The dashboard test schema carries providerConnections but not
		// proxyPools; add the minimal columns InsertProxyPool writes so the
		// pool fixture is real rather than stubbed.
		if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
			id TEXT PRIMARY KEY,
			isActive INTEGER DEFAULT 1,
			testStatus TEXT,
			data TEXT NOT NULL,
			createdAt TEXT NOT NULL,
			updatedAt TEXT NOT NULL
		)`); err != nil {
			t.Fatalf("create proxyPools: %v", err)
		}
		router := setupTestRouter(repo)
		pool, err := repo.InsertProxyPool(db.ProxyPoolData{
			Name: "egress-a", ProxyURL: "http://127.0.0.1:8888", Type: "http",
		}, true)
		if err != nil {
			t.Fatalf("insert pool: %v", err)
		}
		poolID, _ := pool["id"].(string)
		return repo, router, poolID
	}

	t.Run("relogin by name overwrite keeps the pool", func(t *testing.T) {
		repo, router, poolID := setup(t)
		first := postConnection(t, router,
			`{"provider":"opencode","name":"Work account","apiKey":"token-1","proxyPoolId":"`+poolID+`"}`)
		if first.Code != http.StatusOK {
			t.Fatalf("first create = %d: %s", first.Code, first.Body)
		}
		var created map[string]any
		_ = json.Unmarshal(first.Body.Bytes(), &created)
		firstID, _ := created["id"].(string)

		// A re-login posts the same (provider, name) with allowOverwrite and
		// no proxyPoolId field — the login modal does not carry it.
		second := postConnection(t, router,
			`{"provider":"opencode","name":"Work account","apiKey":"token-2","allowOverwrite":true}`)
		if second.Code != http.StatusOK {
			t.Fatalf("relogin = %d: %s", second.Code, second.Body)
		}
		stored, err := repo.GetProviderConnectionByID(firstID)
		if err != nil || stored == nil {
			t.Fatalf("re-read connection: %v", err)
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(stored.Data), &data); err != nil {
			t.Fatalf("decode stored data: %v", err)
		}
		if got, _ := data["apiKey"].(string); got != "token-2" {
			t.Errorf("key was not rotated: %q", got)
		}
		if got, _ := data["proxyPoolId"].(string); got != poolID {
			t.Errorf("proxyPoolId = %q after re-login, want preserved %q (operator saw 'none')", got, poolID)
		}
	})

	t.Run("an explicit unbind on the edit path still clears the pool", func(t *testing.T) {
		repo, _, poolID := setup(t)
		if err := repo.CreateProviderConnectionFull("conn-unbind", "opencode", "apikey", "Account", nil,
			`{"apiKey":"k1","proxyPoolId":"`+poolID+`"}`); err != nil {
			t.Fatalf("seed: %v", err)
		}
		router := setupTestRouter(repo)
		// The edit modal unbinds by sending proxyPoolId: null on PUT. The
		// preservation fix must not swallow that.
		req := httptest.NewRequest(http.MethodPut, "/api/connections/conn-unbind",
			bytes.NewReader([]byte(`{"proxyPoolId":null}`)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("unbind = %d: %s", rec.Code, rec.Body)
		}
		stored, err := repo.GetProviderConnectionByID("conn-unbind")
		if err != nil || stored == nil {
			t.Fatalf("re-read: %v", err)
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(stored.Data), &data); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if _, has := data["proxyPoolId"]; has {
			t.Errorf("proxyPoolId still present after explicit unbind: %v", data["proxyPoolId"])
		}
	})
}
