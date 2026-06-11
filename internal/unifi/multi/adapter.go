package multi

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"parking-system/internal/event"
	"parking-system/internal/unifi"
)

// Adapter fans in events from multiple UniFi providers.
// UnlockDoor is delegated to the first provider (default/global route).
type Adapter struct {
	providers []unifi.AccessProvider
	log       *slog.Logger
}

func New(providers []unifi.AccessProvider, log *slog.Logger) *Adapter {
	return &Adapter{providers: providers, log: log}
}

func (a *Adapter) UnlockDoor(ctx context.Context, doorID string) error {
	if len(a.providers) == 0 {
		return fmt.Errorf("no unifi providers configured")
	}
	return a.providers[0].UnlockDoor(ctx, doorID)
}

func (a *Adapter) StreamEvents(ctx context.Context) (<-chan event.Event, error) {
	out := make(chan event.Event, 128)
	if len(a.providers) == 0 {
		close(out)
		return out, nil
	}

	var wg sync.WaitGroup
	for idx, p := range a.providers {
		ch, err := p.StreamEvents(ctx)
		if err != nil {
			return nil, fmt.Errorf("open event stream for provider %d: %w", idx, err)
		}

		wg.Add(1)
		go func(i int, in <-chan event.Event) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case ev, ok := <-in:
					if !ok {
						if a.log != nil {
							a.log.Warn("unifi provider stream closed", "provider_index", i)
						}
						return
					}
					select {
					case out <- ev:
					case <-ctx.Done():
						return
					}
				}
			}
		}(idx, ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out, nil
}
