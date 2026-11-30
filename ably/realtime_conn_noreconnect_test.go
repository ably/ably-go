//go:build !integration
// +build !integration

package ably_test

import (
	"testing"

	"github.com/ably/ably-go/ably"
)

func TestRealtimeConn_NoReconnect(t *testing.T) {
	t.Run("fails rather than reconnecting when the transport fails", func(t *testing.T) {
		client, changes, d := connectedPipeClient(t, ably.WithKey("fake.key:secret"), ably.WithNoReconnect(true))
		d.in <- nil // EOF
		expectState(t, changes, ably.ConnectionStateDisconnected)
		expectState(t, changes, ably.ConnectionStateFailed)
		assertStays(t, ably.ConnectionStateFailed, client, changes, d.count, 0)
		if got := d.count(); got != 1 {
			t.Errorf("dials = %d, want 1", got)
		}
	})

	t.Run("fails rather than retrying when the first dial fails", func(t *testing.T) {
		d := newFailingDialer(0)
		client, changes := newClientWithDialer(t, d.dial, ably.WithKey("fake.key:secret"), ably.WithNoReconnect(true))
		client.Connect()
		expectState(t, changes, ably.ConnectionStateConnecting)
		expectState(t, changes, ably.ConnectionStateFailed)
		assertStays(t, ably.ConnectionStateFailed, client, changes, d.count, 0)
		if got := d.count(); got != 1 {
			t.Errorf("dials = %d, want 1", got)
		}
	})
}
