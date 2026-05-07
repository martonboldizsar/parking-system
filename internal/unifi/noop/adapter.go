// Package noop provides a no-op / injectable UniFi Access provider for dev and test use.
package noop

import (
	"context"
	"sync"
	"time"

	"parking-system/internal/event"

	"github.com/google/uuid"
)

// Adapter is a no-op AccessProvider. UnlockDoor always succeeds silently.
// Events can be injected at runtime via SendLPR / SendEvent, making it
// possible to exercise the full session pipeline without real hardware.
type Adapter struct {
	mu          sync.Mutex
	subscribers []chan event.Event
}

// New returns a new injectable no-op adapter.
func New() *Adapter { return &Adapter{} }

// UnlockDoor is a no-op — it always returns nil.
func (a *Adapter) UnlockDoor(_ context.Context, _ string) error {
	return nil
}

// StreamEvents returns a channel that receives any events injected via SendEvent.
// The channel is closed when ctx is cancelled.
func (a *Adapter) StreamEvents(ctx context.Context) (<-chan event.Event, error) {
	ch := make(chan event.Event, 32)
	a.mu.Lock()
	a.subscribers = append(a.subscribers, ch)
	a.mu.Unlock()

	go func() {
		<-ctx.Done()
		a.mu.Lock()
		defer a.mu.Unlock()
		for i, sub := range a.subscribers {
			if sub == ch {
				a.subscribers = append(a.subscribers[:i], a.subscribers[i+1:]...)
				break
			}
		}
		close(ch)
	}()

	return ch, nil
}

// SendEvent broadcasts an event to all active StreamEvents subscribers.
func (a *Adapter) SendEvent(ev event.Event) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, ch := range a.subscribers {
		select {
		case ch <- ev:
		default: // drop if consumer is slow; don't block
		}
	}
}

// SendLPR is a convenience helper that constructs and broadcasts an LPR event.
// direction must be "entry" or "exit".
// unifiDoorID is the raw UniFi door ID that maps to a configured Gate row.
func (a *Adapter) SendLPR(plate, direction, unifiDoorID string) {
	a.SendEvent(event.Event{
		ID:              uuid.New().String(),
		Type:            event.TypeLPRDetected,
		SourceSystem:    event.SourceUnifiAccess,
		SourceTimestamp: time.Now().UTC(),
		ReceivedAt:      time.Now().UTC(),
		Payload: map[string]any{
			"license_plate": plate,
			"direction":     direction,
			"unifi_door_id": unifiDoorID,
			"device_id":     unifiDoorID,
			"confidence":    0.99,
		},
	})
}
