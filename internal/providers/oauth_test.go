// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers

import (
	"testing"
	"time"
)

// A token endpoint may omit expires_in: OAuth 2.0 makes it optional. A zero
// ExpiresIn means "lifetime unknown", not "already expired" — stamping
// expiresAt=now makes IsExpired true immediately, so every request refreshes
// again.
func TestBuildConnectionUpdateZeroExpiresInIsNotExpired(t *testing.T) {
	update := (&OAuthTokenResponse{AccessToken: "new-access"}).BuildConnectionUpdate()

	raw, ok := update["expiresAt"].(string)
	if !ok {
		t.Fatalf("expiresAt missing from update: %v", update)
	}
	expiresAt, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("expiresAt %q is not RFC3339: %v", raw, err)
	}
	if expiresAt.Before(time.Now()) {
		t.Fatalf("expiresAt = %s is in the past", raw)
	}
	if (&OAuthConnectionData{AccessToken: "new-access", ExpiresAt: raw}).IsExpired() {
		t.Fatalf("expiresAt = %s, connection is already expired", raw)
	}
}
