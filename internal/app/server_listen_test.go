// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"net"
	"testing"
)

func TestListenServerReturnsBindError(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	defer occupied.Close()

	ln, err := listenServer(occupied.Addr().String())
	if err == nil {
		_ = ln.Close()
		t.Fatal("listenServer succeeded on an occupied address")
	}
}
