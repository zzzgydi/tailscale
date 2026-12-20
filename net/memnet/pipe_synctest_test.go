//go:build go1.25

//go:debug asynctimerchan=0

// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package memnet

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestDeadlineAfterClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPipe("p1", 1<<16)
		p.Close()
		dl := time.Now().Add(time.Hour)
		if err := p.SetReadDeadline(dl); err != nil {
			t.Fatal(err)
		}
		if err := p.SetWriteDeadline(dl); err != nil {
			t.Fatal(err)
		}
	})
}
