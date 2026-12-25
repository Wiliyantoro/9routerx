// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/middleware"
)

// TestProvideRouterUsesConfiguredBodyLimit pins A1: the router applies the
// operator-configured JSON ceiling when set, and the 10MB default when unset
// (an unconfigured gateway stays byte-identical). ProvideRouter needs a repo,
// so this pins the resolver seam the router calls through.
func TestResolveMaxBodyBytesDefaultUnchanged(t *testing.T) {
	if got := middleware.ResolveMaxBodyBytes(0); got != middleware.DefaultMaxBodySize {
		t.Errorf("unset body limit = %d, want default %d", got, middleware.DefaultMaxBodySize)
	}
	if got := middleware.ResolveMaxBodyBytes(30 << 20); got != 30<<20 {
		t.Errorf("configured body limit = %d, want 30MB", got)
	}
}
