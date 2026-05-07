// Package unifi defines the provider interface for UniFi Access hardware integration.
package unifi

import (
	"context"

	"parking-system/internal/event"
)

// AccessProvider abstracts communication with a UniFi Access controller.
// The native adapter targets the local controller REST/WebSocket API;
// the noop adapter is used in tests and non-UniFi deployments.
type AccessProvider interface {
	// UnlockDoor sends an unlock command to the given UniFi door ID.
	UnlockDoor(ctx context.Context, doorID string) error

	// StreamEvents opens a WebSocket subscription and returns a channel of
	// normalised events. The channel is closed when ctx is cancelled.
	StreamEvents(ctx context.Context) (<-chan event.Event, error)
}
