package app

import (
	"log"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/providers/freemilk"
)

// resolveFreeMilkEnabled is the runtime gate. A stored settings row always
// wins; FREEMILK_ENABLED is only the fallback for a fresh install or a repo
// that is not readable yet.
func resolveFreeMilkEnabled(repo *db.Repo, envDefault bool) bool {
	if repo == nil {
		return envDefault
	}
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		return envDefault
	}
	if v, ok := raw["freemilkEnabled"].(bool); ok {
		return v
	}
	return envDefault
}

// seedFreeMilkEnabled copies the env value into settings only when the key has
// never been stored. Settings are restored before this runs, so a dashboard
// toggle (or a restored backup) is never overwritten on restart.
func seedFreeMilkEnabled(repo *db.Repo, envDefault bool) {
	if repo == nil {
		return
	}
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		return
	}
	if _, ok := raw["freemilkEnabled"]; ok {
		return
	}
	if err := repo.UpdateSettingsRaw(map[string]any{"freemilkEnabled": envDefault}); err != nil {
		log.Printf("[freemilk] seeding freemilkEnabled failed: %v", err)
	}
}

// wireFreeMilkGate seeds the settings row once and publishes the lazy gate.
func wireFreeMilkGate(repo *db.Repo, envDefault bool) {
	seedFreeMilkEnabled(repo, envDefault)
	freemilk.SetEnabled(envDefault)
	freemilk.SetEnabledProvider(func() bool {
		return resolveFreeMilkEnabled(repo, envDefault)
	})
}
