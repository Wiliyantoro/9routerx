// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"errors"
	"strings"
)

// Three more CLI clients, ported from upstream's cli-tools routes:
//
//   - smelt:     ~/.smelt/config.json   (JSON, gateway keys at the root)
//   - forge:     ~/.forge/config.toml   (TOML, [openai] table)
//   - codewhale: ~/.codewhale/config.toml (TOML, [openai] table)
//
// The two TOML clients differ only in their directory, so they share one
// adapter body; smelt's root-level JSON keys are a different shape and get
// their own.

// smeltManagedBy marks the keys this adapter owns. Upstream writes
// `_managedBy: "xrouter"`; this is the same marker under this gateway's name.
const smeltManagedBy = "9routerx"

type smeltAdapter struct{ baseAdapter }

func newSmeltAdapter() Adapter {
	return smeltAdapter{baseAdapter{id: "smelt", paths: smeltPaths}}
}

func (a smeltAdapter) Plan(opts Options) ([]FilePlan, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return nil, err
	}
	edits := []Edit{
		{KeyPath: []string{"baseUrl"}, Value: withV1(opts.BaseURL), CreateIfMissing: true},
		{KeyPath: []string{"apiKey"}, Value: opts.APIKey, CreateIfMissing: true},
	}
	if opts.Model != "" {
		edits = append(edits, Edit{KeyPath: []string{"model"}, Value: opts.Model, CreateIfMissing: true})
	}
	edits = append(edits, Edit{KeyPath: []string{"_managedBy"}, Value: smeltManagedBy, CreateIfMissing: true})
	return []FilePlan{{File: paths.Files[0], Edits: edits}}, nil
}

func (a smeltAdapter) Apply(opts Options) (Result, error) {
	plans, err := a.Plan(opts)
	if err != nil {
		return Result{}, err
	}
	return applyPlans(plans, nil)
}

func (a smeltAdapter) Reset(opts Options) (Result, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return Result{}, err
	}
	res, err := applyPlans([]FilePlan{{File: paths.Files[0], Edits: []Edit{
		{KeyPath: []string{"_managedBy"}, Delete: true},
		{KeyPath: []string{"model"}, Delete: true},
		{KeyPath: []string{"apiKey"}, Delete: true},
		{KeyPath: []string{"baseUrl"}, Delete: true},
	}}}, nil)
	if err != nil {
		return res, err
	}
	// Like upstream: a config left with nothing is removed, not kept as "{}".
	if configLeftEmpty(paths.Files[0]) {
		rm, err := removeFileIfExists(paths.Files[0])
		if err != nil {
			return res, err
		}
		res.Changed = res.Changed || rm
	}
	return res, nil
}

// tomlOpenAIAdapter is forge and codewhale: one [openai] table in a TOML file.
type tomlOpenAIAdapter struct{ baseAdapter }

func newForgeAdapter() Adapter {
	return tomlOpenAIAdapter{baseAdapter{id: "forge", paths: forgePaths}}
}

func newCodewhaleAdapter() Adapter {
	return tomlOpenAIAdapter{baseAdapter{id: "codewhale", paths: codewhalePaths}}
}

func (a tomlOpenAIAdapter) Plan(opts Options) ([]FilePlan, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return nil, err
	}
	edits := []Edit{
		{KeyPath: []string{"openai", "api_key"}, Value: opts.APIKey, CreateIfMissing: true},
		{KeyPath: []string{"openai", "base_url"}, Value: withV1(opts.BaseURL), CreateIfMissing: true},
	}
	if opts.Model != "" {
		edits = append(edits, Edit{KeyPath: []string{"openai", "model"}, Value: opts.Model, CreateIfMissing: true})
	}
	return []FilePlan{{File: paths.Files[0], Edits: edits}}, nil
}

func (a tomlOpenAIAdapter) Apply(opts Options) (Result, error) {
	plans, err := a.Plan(opts)
	if err != nil {
		return Result{}, err
	}
	return applyPlans(plans, nil)
}

func (a tomlOpenAIAdapter) Reset(opts Options) (Result, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return Result{}, err
	}
	edits := []Edit{
		{KeyPath: []string{"openai", "model"}, Delete: true},
		{KeyPath: []string{"openai", "base_url"}, Delete: true},
		{KeyPath: []string{"openai", "api_key"}, Delete: true},
	}
	// Upstream drops the whole [openai] table. This only does that when the
	// table holds nothing but our keys: a user's own [openai] setting is not
	// this adapter's to delete.
	if !openAIHasForeignKeys(paths.Files[0]) {
		edits = append(edits, Edit{KeyPath: []string{"openai"}, Delete: true})
	}
	res, err := applyPlans([]FilePlan{{File: paths.Files[0], Edits: edits}}, nil)
	if err != nil {
		return res, err
	}
	if configLeftEmpty(paths.Files[0]) {
		rm, err := removeFileIfExists(paths.Files[0])
		if err != nil {
			return res, err
		}
		res.Changed = res.Changed || rm
	}
	return res, nil
}

// ourOpenAIKeys are the [openai] keys this adapter writes.
var ourOpenAIKeys = map[string]bool{"api_key": true, "base_url": true, "model": true}

// openAIHasForeignKeys reports whether [openai] holds anything this adapter
// did not write. An unreadable file answers true: keeping a table is the
// recoverable mistake, deleting user data is not.
func openAIHasForeignKeys(file TargetFile) bool {
	g, err := resolveGuard(file.Dir, relFromDir(file.Dir, file.Path))
	if err != nil {
		return !errors.Is(err, ErrBaseMissing)
	}
	b, err := readThroughGuard(g)
	if err != nil || len(b) == 0 {
		return err != nil
	}
	doc, err := scanTOML(parseableTOML(b), b)
	if err != nil {
		return true
	}
	for _, kv := range doc.kvs {
		if len(kv.fullPath) < 2 || kv.fullPath[0] != "openai" {
			continue
		}
		if len(kv.fullPath) == 2 && ourOpenAIKeys[kv.fullPath[1]] {
			continue
		}
		return true
	}
	return false
}

// configLeftEmpty reports whether a file holds nothing worth keeping: no
// content at all, or for JSON just an empty object. Comments and whitespace
// count as content, so a file the user annotated is never removed.
func configLeftEmpty(file TargetFile) bool {
	g, err := resolveGuard(file.Dir, relFromDir(file.Dir, file.Path))
	if err != nil {
		return false
	}
	b, err := readThroughGuard(g)
	if err != nil {
		return false
	}
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" {
		return true
	}
	return file.Format == FormatJSONC && trimmed == "{}"
}
