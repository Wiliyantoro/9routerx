// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/resilience"
)

// AdmissionOptions builds the per-account admission gate options from the
// operator's settings (providerMaxConcurrency / providerMaxQueue), falling
// back to the shipped defaults when the repo is absent or a stored value is
// invalid.
//
// It is exported so the dashboard's settings handler can push a changed bound
// onto the live controller without rebuilding the handler.
func AdmissionOptions(repo *db.Repo) resilience.SemaphoreOptions {
	maxConcurrency, maxQueue := db.DefaultProviderMaxConcurrency, db.DefaultProviderMaxQueue
	if repo != nil {
		maxConcurrency, maxQueue = repo.GetAdmissionSettings()
	}
	return resilience.SemaphoreOptions{
		MaxConcurrency: maxConcurrency,
		MaxQueueSize:   maxQueue,
	}
}

// newAdmissionController builds the default controller with the operator's
// admission bounds applied.
func newAdmissionController(repo *db.Repo) *resilience.Controller {
	c := resilience.DefaultController()
	c.SetSemaphoreOptions(AdmissionOptions(repo))
	return c
}
