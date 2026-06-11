package reloadable

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"parking-system/internal/event"
	"parking-system/internal/unifi"
	"parking-system/internal/unifi/multi"
)

// Builder returns the current set of UniFi providers that should be active.
type Builder func(ctx context.Context) ([]unifi.AccessProvider, error)

// Adapter keeps a long-lived event stream open while hot-reloading provider
// sources (site UniFi configs) on a fixed interval.
type Adapter struct {
	builder        Builder
	reloadInterval time.Duration
	unlockProvider unifi.AccessProvider
	log            *slog.Logger
}

func New(builder Builder, reloadInterval time.Duration, unlockProvider unifi.AccessProvider, log *slog.Logger) *Adapter {
	if reloadInterval <= 0 {
		reloadInterval = 30 * time.Second
	}
	return &Adapter{
		builder:        builder,
		reloadInterval: reloadInterval,
		unlockProvider: unlockProvider,
		log:            log,
	}
}

func (a *Adapter) UnlockDoor(ctx context.Context, doorID string) error {
	if a.unlockProvider == nil {
		return fmt.Errorf("no unlock provider configured")
	}
	return a.unlockProvider.UnlockDoor(ctx, doorID)
}

func (a *Adapter) StreamEvents(ctx context.Context) (<-chan event.Event, error) {
	out := make(chan event.Event, 128)

	go func() {
		defer close(out)

		for {
			if ctx.Err() != nil {
				return
			}

			providers, err := a.builder(ctx)
			if err != nil {
				if a.log != nil {
					a.log.Warn("reloadable unifi builder failed", "error", err)
				}
				if !sleepWithContext(ctx, 2*time.Second) {
					return
				}
				continue
			}
			if len(providers) == 0 {
				if a.log != nil {
					a.log.Warn("reloadable unifi: no providers configured")
				}
				if !sleepWithContext(ctx, a.reloadInterval) {
					return
				}
				continue
			}

			mux := multi.New(providers, a.log)
			runCtx, cancel := context.WithCancel(ctx)
			in, err := mux.StreamEvents(runCtx)
			if err != nil {
				cancel()
				if a.log != nil {
					a.log.Warn("reloadable unifi: open stream failed", "error", err)
				}
				if !sleepWithContext(ctx, 2*time.Second) {
					return
				}
				continue
			}

			timer := time.NewTimer(a.reloadInterval)
		inner:
			for {
				select {
				case <-ctx.Done():
					cancel()
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					return
				case <-timer.C:
					cancel()
					break inner
				case ev, ok := <-in:
					if !ok {
						cancel()
						break inner
					}
					select {
					case out <- ev:
					case <-ctx.Done():
						cancel()
						if !timer.Stop() {
							select {
							case <-timer.C:
							default:
							}
						}
						return
					}
				}
			}

			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
	}()

	return out, nil
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
