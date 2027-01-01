// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package mitm

import "testing"

func TestRemoveHostsBlockLeavesUnterminatedBlock(t *testing.T) {
	const content = "127.0.0.1 localhost\n# 9router-mitm\n127.0.0.1 example.com\n10.0.0.1 other\n"
	if got := removeHostsBlock(content); got != content {
		t.Fatalf("unterminated block was modified:\n%s", got)
	}
}

func TestRemoveHostsBlockDropsTerminatedBlock(t *testing.T) {
	const content = "127.0.0.1 localhost\n# 9router-mitm\n127.0.0.1 example.com\n# end 9router-mitm\n10.0.0.1 other\n"
	const want = "127.0.0.1 localhost\n10.0.0.1 other\n"
	if got := removeHostsBlock(content); got != want {
		t.Fatalf("removeHostsBlock = %q, want %q", got, want)
	}
}
