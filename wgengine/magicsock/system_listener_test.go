// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package magicsock

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestInjectedPacketListener(t *testing.T) {
	want := errors.New("listener called")
	c := Conn{packetListener: func(_ context.Context, network, addr string) (net.PacketConn, error) {
		if network != "udp4" || addr != ":41641" {
			t.Fatalf("listen %q %q", network, addr)
		}
		return nil, want
	}}
	_, _, err := c.listenGroup("udp4", 41641)
	if !errors.Is(err, want) {
		t.Fatalf("listenGroup error = %v, want injected failure", err)
	}
}
