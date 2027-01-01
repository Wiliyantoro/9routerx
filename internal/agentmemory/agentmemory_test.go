// 9RouterX — source port and modifications by https://github.com/yanstd888/
package agentmemory

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/sessionvault"
	"github.com/yanstd888/9routerx/internal/vault"
)

// newTestStore opens a temp SQLite database for the session vault, with the
// vault attached so the distill path reads sealed records through Load.
func newTestStore(t *testing.T) *sessionvault.Store {
	t.Helper()
	tmpFile, err := os.CreateTemp("", "test_agentmemory_*.sqlite")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	tmpFile.Close()
	database, err := db.OpenDatabase(tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("OpenDatabase: %v", err)
	}
	if err := db.EnsureKeiRouterTables(database); err != nil {
		database.Close()
		os.Remove(tmpFile.Name())
		t.Fatalf("EnsureKeiRouterTables: %v", err)
	}
	t.Cleanup(func() {
		database.Close()
		os.Remove(tmpFile.Name())
	})
	repo := db.NewRepo(database)
	key := make([]byte, vault.KeySize)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("read random key: %v", err)
	}
	v, err := vault.New(key)
	if err != nil {
		t.Fatalf("vault.New: %v", err)
	}
	repo.SetVault(v)
	return sessionvault.New(repo)
}

var testNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func TestStoreWaitStopsWhenContextCanceled(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "agentmemory.json"))
	if err := s.lock(context.Background()); err != nil {
		t.Fatalf("hold store: %v", err)
	}
	defer s.unlock()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ops := map[string]func(context.Context) error{
		"AllContext": func(ctx context.Context) error {
			_, err := s.AllContext(ctx)
			return err
		},
		"Distill": func(ctx context.Context) error {
			_, err := s.Distill(ctx, nil, time.Now())
			return err
		},
	}
	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			done := make(chan error, 1)
			go func() { done <- op(ctx) }()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("err = %v, want context.Canceled", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("operation waited for the store after its context was canceled")
			}
		})
	}
}

// Two paraphrases in different languages with the same subject matter pick
// the same top topics: the extractor reads words, not grammar.
func TestParaphrasesShareTopics(t *testing.T) {
	id := Topics("tolong jalankan docker compose milik kita di server", 2)
	en := Topics("please run docker compose for us on the server", 2)
	if len(id) != 2 || len(en) != 2 {
		t.Fatalf("topics = %v / %v, want two each", id, en)
	}
	for i := range id {
		if id[i] != en[i] {
			t.Fatalf("topics = %v / %v, want the same", id, en)
		}
	}
}

// The score is a pure function of the token counts: repeated runs, and the
// same counts reached in another order, give the identical float bits.
func TestScoreIsStable(t *testing.T) {
	a := Tokens("docker compose deploy server production")
	b := Tokens("production server deploy compose docker")
	base := Similarity(a, b)
	if base == 0 {
		t.Fatalf("similarity = 0 for texts sharing every word")
	}
	for i := 0; i < 200; i++ {
		if got := Similarity(a, b); math.Float64bits(got) != math.Float64bits(base) {
			t.Fatalf("run %d: similarity = %v, want %v", i, got, base)
		}
	}
	reordered := Tokens("production server deploy compose docker")
	if got := Similarity(reordered, b); math.Float64bits(got) != math.Float64bits(base) {
		t.Fatalf("reordered similarity = %v, want %v", got, base)
	}
	if got := Similarity(a, nil); got != 0 {
		t.Fatalf("similarity with nothing = %v, want 0", got)
	}
}

// A gateway record fixture stored in the session vault is readable through
// the existing unseal path, and what it says becomes a memory.
func TestDistillReadsGatewayRecord(t *testing.T) {
	sv := newTestStore(t)
	ctx := context.Background()
	if err := sv.Store(ctx, "deepseek-web", "a@x.com",
		"user: deploy docker compose stack to production server\nassistant: done"); err != nil {
		t.Fatalf("Store: %v", err)
	}
	st := Open(Path(t.TempDir()))
	res, err := st.Distill(ctx, sv, testNow)
	if err != nil {
		t.Fatalf("Distill: %v", err)
	}
	if res.Read != 1 || res.Added != 1 {
		t.Fatalf("result = %+v, want read 1 added 1", res)
	}
	all, err := st.All()
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("memories = %+v, want one", all)
	}
	m := all[0]
	if m.Scope != "deepseek-web" || m.Account != "a@x.com" {
		t.Fatalf("memory = %+v, want the deepseek-web record", m)
	}
	for _, want := range []string{"docker", "compose", "deploy", "server"} {
		if !strings.Contains(m.Text, want) {
			t.Fatalf("memory text = %q, want %q", m.Text, want)
		}
	}
	// Nothing changed since: the cursor keeps the second run from reading it
	// again, so the same record never becomes a second memory.
	res, err = st.Distill(ctx, sv, testNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("second Distill: %v", err)
	}
	if res.Read != 0 || res.Added != 0 {
		t.Fatalf("second result = %+v, want nothing read or added", res)
	}
	all, _ = st.All()
	if len(all) != 1 {
		t.Fatalf("memories after second run = %+v, want one", all)
	}
}

// What looks like a credential is never kept, in any field of a memory: the
// distill reads records that hold login material.
func TestDistillNeverKeepsSecrets(t *testing.T) {
	sv := newTestStore(t)
	ctx := context.Background()
	secret := "cookie: __Host-auth=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.SUPERSECRETSIGNATURE; token=abc123def456ghi789"
	if err := sv.Store(ctx, "chatgpt-web", "b@x.com", secret); err != nil {
		t.Fatalf("Store: %v", err)
	}
	st := Open(Path(t.TempDir()))
	if _, err := st.Distill(ctx, sv, testNow); err != nil {
		t.Fatalf("Distill: %v", err)
	}
	all, err := st.All()
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	for _, m := range all {
		kept := m.Text + " " + strings.Join(m.Topics, " ")
		for _, leak := range []string{"SUPERSECRETSIGNATURE", "abc123def456ghi789", "eyJhbGci"} {
			if strings.Contains(kept, leak) {
				t.Fatalf("memory kept a secret: %q", kept)
			}
		}
	}
}

// With no file and no operator action, the feature is off: nothing is read
// and nothing is written, so a fresh install behaves as it did before.
func TestDefaultsToOff(t *testing.T) {
	dir := t.TempDir()
	st := Open(Path(dir))
	all, err := st.All()
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("memories = %+v, want none", all)
	}
	if _, err := os.Stat(Path(dir)); !os.IsNotExist(err) {
		t.Fatalf("stat = %v, want the file not to exist", err)
	}
}

// Two records saying the same thing leave one memory: alike topics are the
// same memory, and the second is counted as skipped.
func TestDistillDedupesAlikeRecords(t *testing.T) {
	sv := newTestStore(t)
	ctx := context.Background()
	for _, account := range []string{"a@x.com", "b@x.com"} {
		if err := sv.Store(ctx, "gemini-web", account, "deploy docker compose to the server"); err != nil {
			t.Fatalf("Store %s: %v", account, err)
		}
	}
	st := Open(Path(t.TempDir()))
	res, err := st.Distill(ctx, sv, testNow)
	if err != nil {
		t.Fatalf("Distill: %v", err)
	}
	if res.Read != 2 || res.Added != 1 || res.Skipped != 1 {
		t.Fatalf("result = %+v, want read 2 added 1 skipped 1", res)
	}
}
