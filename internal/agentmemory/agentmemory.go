// 9RouterX — source port and modifications by https://github.com/yanstd888/
//
// Package agentmemory distills memories from the stored web sessions and
// ranks them with a deterministic topic embedder: token counts and cosine
// similarity in pure Go, no model, no ONNX, no cgo. The memory file is the
// only state, and nothing runs until an operator asks for a distill.
package agentmemory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/yanstd888/9routerx/internal/sessionvault"
)

// Memory is one distilled record: the topics a stored session carried, never
// the session material itself.
type Memory struct {
	// Scope is the provider the record came from.
	Scope string `json:"scope"`
	// Account is the account id the record was stored under.
	Account string `json:"account,omitempty"`
	// Topics are the words the extractor kept, most telling first.
	Topics []string `json:"topics"`
	// Text is the topics joined, what the dashboard shows.
	Text string `json:"text"`
	// At is when the distill that made this memory ran.
	At string `json:"at"`
}

// State is what the memory file holds: the memories and, per record, the
// session stamp last read, so a record is never distilled twice unchanged.
type State struct {
	Cursors  map[string]string `json:"cursors,omitempty"`
	Memories []Memory          `json:"memories,omitempty"`
}

// Result is what one distill did.
type Result struct {
	Read    int `json:"read"`
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}

// maxPerScope caps the memories kept for one provider, oldest dropped first.
const maxPerScope = 20

// dedupeAt is how alike two topic sets must be to count as one memory.
const dedupeAt = 0.8

// Store is the memory file: one JSON document, read before every write and
// written whole through a temporary file.
type Store struct {
	path string
	sem  chan struct{}
}

// Path is where the memory file lives under a data directory.
func Path(dataDir string) string { return filepath.Join(dataDir, "agentmemory.json") }

// Open points a store at one memory file. Nothing is created until a distill
// writes.
func Open(path string) *Store { return &Store{path: path, sem: make(chan struct{}, 1)} }

// lock takes the store for one read-modify-write, giving up when ctx is
// cancelled so a waiting request does not outlive its client.
func (s *Store) lock(ctx context.Context) error {
	select {
	case s.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Store) unlock() { <-s.sem }

// All answers the memories on file, none when the file does not exist.
func (s *Store) All() ([]Memory, error) {
	return s.AllContext(context.Background())
}

// AllContext is All with a cancellable wait for the store.
func (s *Store) AllContext(ctx context.Context) ([]Memory, error) {
	if err := s.lock(ctx); err != nil {
		return nil, err
	}
	defer s.unlock()
	st, err := s.read()
	if err != nil {
		return nil, err
	}
	return st.Memories, nil
}

// Distill reads every stored session through the vault's existing unseal
// path, extracts the topics of each record not read since it last changed,
// and keeps one memory per subject. Records that fail to read are left for
// the next run: their cursor does not move.
func (s *Store) Distill(ctx context.Context, sessions *sessionvault.Store, now time.Time) (Result, error) {
	if err := s.lock(ctx); err != nil {
		return Result{}, err
	}
	defer s.unlock()
	var res Result
	st, err := s.read()
	if err != nil {
		return res, err
	}
	entries, err := sessions.List(ctx)
	if err != nil {
		return res, err
	}
	var failed []error
	changed := false
	for _, e := range entries {
		if ctx.Err() != nil {
			return res, ctx.Err()
		}
		key := e.Provider + "/" + e.AccountID
		stamp := e.CreatedAt + "|" + e.LastValidated
		if st.Cursors[key] == stamp {
			continue
		}
		data, err := sessions.Load(ctx, e.Provider, e.AccountID)
		if err != nil {
			// A read that failed now says nothing of the record: neither its
			// cursor nor its memory moves, and the next run reads it again.
			failed = append(failed, err)
			continue
		}
		res.Read++
		if st.Cursors == nil {
			st.Cursors = map[string]string{}
		}
		st.Cursors[key] = stamp
		changed = true
		topics := Topics(data, 8)
		if len(topics) < 2 {
			continue
		}
		if alike(st.Memories, e.Provider, topics) {
			res.Skipped++
			continue
		}
		st.Memories = append(st.Memories, Memory{
			Scope:   e.Provider,
			Account: e.AccountID,
			Topics:  topics,
			Text:    strings.Join(topics, ", "),
			At:      now.UTC().Format(time.RFC3339),
		})
		st.Memories = trimScope(st.Memories, e.Provider)
		res.Added++
	}
	if changed {
		if err := s.write(st); err != nil {
			return res, err
		}
	}
	return res, errors.Join(failed...)
}

// alike says topics say again what a memory of the same scope already says.
func alike(memories []Memory, scope string, topics []string) bool {
	for _, m := range memories {
		if m.Scope == scope && Similarity(topics, m.Topics) >= dedupeAt {
			return true
		}
	}
	return false
}

// trimScope keeps the newest maxPerScope memories of one scope, order kept.
func trimScope(memories []Memory, scope string) []Memory {
	var n int
	for _, m := range memories {
		if m.Scope == scope {
			n++
		}
	}
	for n > maxPerScope {
		for i, m := range memories {
			if m.Scope == scope {
				memories = append(memories[:i], memories[i+1:]...)
				n--
				break
			}
		}
	}
	return memories
}

func (s *Store) read() (State, error) {
	var st State
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, fmt.Errorf("agentmemory: read: %w", err)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, fmt.Errorf("agentmemory: parse %s: %w", s.path, err)
	}
	return st, nil
}

// write replaces the memory file atomically, owner-only: it holds account ids.
func (s *Store) write(st State) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("agentmemory: encode: %w", err)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("agentmemory: mkdir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".agentmemory-*.tmp")
	if err != nil {
		return fmt.Errorf("agentmemory: temp: %w", err)
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("agentmemory: chmod: %w", err)
	}
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("agentmemory: write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("agentmemory: close: %w", err)
	}
	if err := os.Rename(name, s.path); err != nil {
		return fmt.Errorf("agentmemory: rename: %w", err)
	}
	return nil
}

// stopwords are the words that carry no subject in either language the
// gateway sees most: English and Indonesian function words.
var stopwords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "of": true,
	"to": true, "in": true, "on": true, "at": true, "for": true, "with": true,
	"by": true, "from": true, "as": true, "is": true, "are": true, "was": true,
	"were": true, "be": true, "been": true, "it": true, "its": true, "this": true,
	"that": true, "these": true, "those": true, "we": true, "you": true, "i": true,
	"he": true, "she": true, "they": true, "us": true, "our": true, "your": true,
	"my": true, "his": true, "her": true, "their": true, "not": true, "no": true,
	"do": true, "does": true, "did": true, "has": true, "have": true, "had": true,
	"will": true, "would": true, "can": true, "could": true, "should": true,
	"yang": true, "dan": true, "atau": true, "di": true, "ke": true, "dari": true,
	"untuk": true, "dengan": true, "pada": true, "itu": true, "ini": true,
	"adalah": true, "akan": true, "kita": true, "kami": true, "saya": true,
	"aku": true, "kamu": true, "dia": true, "mereka": true, "milik": true,
	"sebuah": true, "para": true, "juga": true, "sudah": true, "belum": true,
	"tolong": true,
}

// maxWord is the longest token kept: past it, a run of letters is far more
// likely a credential fragment than a word.
const maxWord = 16

// Tokens are the words of text the extractor reads: lower case letters only,
// two to maxWord long, no stopword, no hex-looking run. Digits and punctuation
// split words and are never kept: that is where credentials live.
func Tokens(text string) []string {
	var out []string
	fields := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, w := range fields {
		if len(w) < 2 || len(w) > maxWord || stopwords[w] {
			continue
		}
		if strings.IndexFunc(w, func(r rune) bool { return !unicode.IsLetter(r) }) >= 0 {
			// A run that held a digit is a value, not a word: cookie values,
			// tokens and ids all carry one.
			continue
		}
		if len(w) >= 8 && isHex(w) {
			continue
		}
		out = append(out, w)
	}
	return out
}

func isHex(w string) bool {
	for _, r := range w {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

// Topics are the n words of text with the most weight, most telling first:
// term frequency, ties broken by the word so the answer never depends on map
// order.
func Topics(text string, n int) []string {
	counts := map[string]int{}
	for _, w := range Tokens(text) {
		counts[w]++
	}
	type weighted struct {
		word   string
		weight float64
	}
	ws := make([]weighted, 0, len(counts))
	for w, c := range counts {
		ws = append(ws, weighted{w, 1 + math.Log(float64(c))})
	}
	sort.Slice(ws, func(i, j int) bool {
		if ws[i].weight != ws[j].weight {
			return ws[i].weight > ws[j].weight
		}
		return ws[i].word < ws[j].word
	})
	if n > 0 && len(ws) > n {
		ws = ws[:n]
	}
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = w.word
	}
	return out
}

// Similarity is the cosine of two token lists' term counts: 1 for the same
// words in the same proportion, 0 when they share none. The dot runs over
// sorted keys, so the same counts always give the same float.
func Similarity(a, b []string) float64 {
	ca, cb := counts(a), counts(b)
	if len(ca) == 0 || len(cb) == 0 {
		return 0
	}
	keys := make([]string, 0, len(ca))
	for k := range ca {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var dot float64
	for _, k := range keys {
		dot += float64(ca[k]) * float64(cb[k])
	}
	var na, nb float64
	for _, c := range ca {
		na += float64(c * c)
	}
	for _, c := range cb {
		nb += float64(c * c)
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func counts(tokens []string) map[string]int {
	m := make(map[string]int, len(tokens))
	for _, t := range tokens {
		m[t]++
	}
	return m
}
