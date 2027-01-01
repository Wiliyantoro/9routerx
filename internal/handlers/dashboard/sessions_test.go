// 9RouterX — source port and modifications by https://github.com/yanstd888/
package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/sessionvault"
)

// sessionsRouter is the dashboard table over a temp database and a temp data
// dir, so the memory file never lands beside the real installation.
func sessionsRouter(t *testing.T) (chi.Router, *db.Repo) {
	t.Helper()
	t.Setenv("DATA_DIR", t.TempDir())
	repo, cleanup := setupTestDB(t)
	t.Cleanup(cleanup)
	h := NewDashboardHandler(repo)
	r := chi.NewRouter()
	RegisterRoutes(r, h)
	return r, repo
}

const sessionSecret = "cookie: __Host-auth=SUPERSECRETVALUE123; last page: deploy docker"

// The listing carries what the vault lists and nothing of the material: the
// session data never reaches the browser, sealed or not.
func TestHandleSessionsListsMetadataOnly(t *testing.T) {
	router, repo := sessionsRouter(t)
	if err := sessionvault.New(repo).Store(t.Context(), "deepseek-web", "a@x.com", sessionSecret); err != nil {
		t.Fatalf("Store: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "deepseek-web") || !strings.Contains(body, "a@x.com") {
		t.Fatalf("body = %s, want the stored session metadata", body)
	}
	for _, leak := range []string{"SUPERSECRETVALUE123", "sessionData", "SessionData"} {
		if strings.Contains(body, leak) {
			t.Fatalf("body carries %q: %s", leak, body)
		}
	}
}

// With nothing distilled, the memories endpoint answers an empty list: no
// file, no side effect from a GET.
func TestHandleSessionMemoriesDefaultsToEmpty(t *testing.T) {
	router, _ := sessionsRouter(t)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/memories", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var parsed struct {
		Memories []map[string]any `json:"memories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(parsed.Memories) != 0 {
		t.Fatalf("memories = %+v, want none", parsed.Memories)
	}
}

func TestMemoryStoreSharedPerHandler(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	repo, cleanup := setupTestDB(t)
	t.Cleanup(cleanup)
	h := NewDashboardHandler(repo)
	first := h.memoryStore()
	second := h.memoryStore()
	if first != second {
		t.Fatal("memoryStore returned a new store per call; its mutex cannot serialize concurrent distills")
	}
}

// The explicit distill call reads the stored session and the memories page
// then shows its topics, never the session material.
func TestHandleDistillSessions(t *testing.T) {
	router, repo := sessionsRouter(t)
	if err := sessionvault.New(repo).Store(t.Context(), "deepseek-web", "a@x.com", sessionSecret); err != nil {
		t.Fatalf("Store: %v", err)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/sessions/distill", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Read  int `json:"read"`
		Added int `json:"added"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if res.Read != 1 || res.Added != 1 {
		t.Fatalf("result = %+v, want read 1 added 1", res)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/memories", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "docker") {
		t.Fatalf("memories = %d %s, want the distilled topics", rec.Code, body)
	}
	if strings.Contains(body, "SUPERSECRETVALUE123") {
		t.Fatalf("memories carry the session material: %s", body)
	}
}
