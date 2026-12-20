// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package tsnet

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"github.com/metacubex/tailscale/util/dnsname"
	"golang.org/x/net/dns/dnsmessage"
)

func TestLookupHookFallback(t *testing.T) {
	const host = "test.invalid"
	v4 := netip.MustParseAddr("192.0.2.1")
	v6 := netip.MustParseAddr("2001:db8::1")
	called := 0
	s := Server{LookupHook: func(_ context.Context, name string) ([]netip.Addr, error) {
		called++
		if name != host {
			t.Fatalf("lookup %q", name)
		}
		return []netip.Addr{v6, v4}, nil
	}}
	r := s.dnsResolver()
	routed := false
	r.queryDNS = func(context.Context, dnsname.FQDN, dnsmessage.Type) ([]byte, bool, error) {
		return nil, routed, errors.New("unavailable")
	}
	fqdn := dnsname.FQDN(host + ".")
	got := r.lookupCandidate(context.Background(), "ip4", fqdn, host)
	if len(got.ips) != 1 || got.ips[0] != v4 || called != 1 {
		t.Fatalf("host fallback = %+v, calls=%d", got, called)
	}
	routed = true
	got = r.lookupCandidate(context.Background(), "ip4", fqdn, host)
	if len(got.ips) != 0 || called != 1 {
		t.Fatalf("routed lookup escaped to host: %+v, calls=%d", got, called)
	}
}
