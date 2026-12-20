// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build linux && !android

package wgengine

import (
	"context"
	"net"
	"sync/atomic"
	"testing"

	"github.com/metacubex/tailscale-wireguard-go/conn"
	"github.com/metacubex/tailscale/envknob"
	"github.com/metacubex/tailscale/feature/buildfeatures"
	"github.com/metacubex/tailscale/health"
	"github.com/metacubex/tailscale/net/netmon"
	"github.com/metacubex/tailscale/net/tsdial"
	"github.com/metacubex/tailscale/util/eventbus"
	"github.com/metacubex/tailscale/util/usermetric"
)

func TestUserspaceUDPListener(t *testing.T) {
	if !buildfeatures.HasUDPTransport {
		t.Skip("UDP transport disabled")
	}
	envknob.SetenvForTest(t, "TS_DEBUG_MAX_QUEUES", "2")
	envknob.SetenvForTest(t, "TS_DEBUG_ALWAYS_USE_DERP", "false")
	for _, tc := range []struct {
		name          string
		inject        bool
		wantReceivers int // per address family
	}{
		{"default", false, 2},
		{"injected", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := eventbus.New()
			defer bus.Close()
			d := &tsdial.Dialer{Logf: t.Logf}
			defer d.Close()
			var calls4, calls6 atomic.Int32
			if tc.inject {
				d.SystemPacketListener = func(ctx context.Context, network, addr string) (net.PacketConn, error) {
					switch network {
					case "udp4":
						calls4.Add(1)
					case "udp6":
						calls6.Add(1)
					}
					return new(net.ListenConfig).ListenPacket(ctx, network, addr)
				}
			}
			engine, err := NewUserspaceEngine(t.Logf, Config{
				Dialer:        d,
				EventBus:      bus,
				NetMon:        netmon.NewStatic(),
				HealthTracker: health.NewTracker(bus),
				Metrics:       new(usermetric.Registry),
			})
			if err != nil {
				t.Fatal(err)
			}
			defer engine.Close()
			e := engine.(*userspaceEngine)
			names := e.wgdev.Bind().(conn.NamedBind).ReceiveNames()
			if len(names) != 2*tc.wantReceivers+1 { // udp4, udp6 and one DERP receiver
				t.Fatalf("got %v, want %d UDP receivers per family plus DERP", names, tc.wantReceivers)
			}
			if tc.inject {
				v4, v6 := calls4.Load(), calls6.Load()
				if v4 == 0 || v6 == 0 {
					t.Fatal("initial bind bypassed listener")
				}
				e.magicConn.Rebind()
				if calls4.Load() <= v4 || calls6.Load() <= v6 {
					t.Fatal("rebind bypassed listener")
				}
			}
		})
	}
}
