//go:build integration

package integration

import (
	"os"
	"testing"

	"github.com/yanstd888/9routerx/internal/testnet"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("COMMAND_CODE_VERSION_AUTO", "false")
	_ = os.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "false")
	testnet.Seal()
	os.Exit(m.Run())
}
