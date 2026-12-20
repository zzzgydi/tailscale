// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package netstack

import (
	"context"
	"sync"
	"testing"

	"github.com/metacubex/gvisor/pkg/tcpip/stack"
	"github.com/metacubex/gvisor/pkg/tcpip/transport/tcp"
	"github.com/metacubex/gvisor/pkg/tcpip/transport/udp"
	"github.com/metacubex/tailscale/net/tsdial"
	"github.com/metacubex/tailscale/tstime/mono"
)

func TestActiveNetworkReconcileStart(t *testing.T) {
	ns := &Impl{
		ipstack: stack.New(stack.Options{TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol, udp.NewProtocol}}),
		linkEP:  newLinkEndpoint(1, 1280, "", groNotSupported, nil),
		dialer:  new(tsdial.Dialer),
	}
	ns.ctx, ns.ctxCancel = context.WithCancel(context.Background())
	defer ns.Close()

	before := mono.Now()
	if err := ns.Start(nil); err != nil {
		t.Fatal(err)
	}
	if last := mono.Time(ns.lastNetworkReconcile.Load()); last.Before(before) || last.After(mono.Now()) {
		t.Fatalf("expected the first interval to start at Start, got %v", last)
	}
}

func TestActiveNetworkReconcile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ns := &Impl{
		ctx:    ctx,
		linkEP: newLinkEndpoint(1, 1280, "", groNotSupported, nil),
		dialer: new(tsdial.Dialer),
	}
	defer ns.linkEP.Close()
	// Read a real packet from each queue without running the inject goroutines.
	read := func(q outboundQueue) {
		pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{})
		defer pkt.DecRef()
		if err := ns.linkEP.outboundQueues[q].Write(pkt); err != nil {
			t.Error(err)
			return
		}
		got := ns.readOutbound(q)
		if got != pkt {
			t.Errorf("queue %v returned a different packet", q)
		}
		if got != nil {
			got.DecRef()
		}
	}
	queues := []outboundQueue{outboundToHost, outboundLoopback, outboundToWireGuard}
	for _, q := range queues {
		start := int64(mono.Now())
		ns.lastNetworkReconcile.Store(start)
		read(q)
		if ns.lastNetworkReconcile.Load() != start {
			t.Fatalf("queue %v triggered an early check", q)
		}
		ns.lastNetworkReconcile.Store(int64(mono.Now().Add(-activeNetworkReconcileInterval)))
		read(q)
		checked := ns.lastNetworkReconcile.Load()
		if checked < start {
			t.Fatalf("queue %v did not trigger a due check", q)
		}
		for _, other := range queues {
			read(other)
		}
		if ns.lastNetworkReconcile.Load() != checked {
			t.Fatal("queues did not share a single check interval")
		}
	}

	ns.lastNetworkReconcile.Store(0)
	var wg sync.WaitGroup
	for _, q := range queues {
		wg.Add(1)
		go func(q outboundQueue) {
			defer wg.Done()
			read(q)
		}(q)
	}
	wg.Wait()
	if ns.lastNetworkReconcile.Load() == 0 {
		t.Fatal("concurrent traffic missed a due check")
	}
	cancel()
	ns.lastNetworkReconcile.Store(0)
	if ns.readOutbound(outboundToHost) != nil || ns.lastNetworkReconcile.Load() != 0 {
		t.Fatal("shutdown triggered a check without a packet")
	}
}
