// Package noop provides a no-op UniFi Access provider for dev and test use.
package noop

import (
	"context"

	"parking-system/internal/event"
)

// Adapter is a no-op AccessProvider. UnlockDoor always succeeds silently;
// StreamEvents returns a channel that is closed when ctx is cancelled.
type Adapter struct{}

// New returns a new no-op adapter.
func New() *Adapter { return &Adapter{} }

// UnlockDoor is a no-op — it always returns nil.
func (a *Adapter) UnlockDoor(_ context.Context, _ string) error {
	return nil
}

// StreamEvents returns a channel that is immediately closed (no events).
func (a *Adapter) StreamEvents(ctx context.Context) (<-chan event.Event, error) {
	ch := make(chan event.Event)
	go func() {
		<-ctx.Done()
		close(ch)
	}()
	return ch, nil
}
