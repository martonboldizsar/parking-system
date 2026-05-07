package worker

import (
	"context"
	"log/slog"

	"parking-system/internal/event"
	"parking-system/internal/repository"
	"parking-system/internal/service"
	"parking-system/internal/unifi"
)

// Ingestor reads events from an AccessProvider, resolves gate IDs, and
// dispatches LPR events to the session service.
type Ingestor struct {
	provider unifi.AccessProvider
	sessions service.SessionService
	gates    repository.GateRepository
	log      *slog.Logger
}

// NewIngestor creates a new event ingestor.
func NewIngestor(
	provider unifi.AccessProvider,
	sessions service.SessionService,
	gates repository.GateRepository,
	log *slog.Logger,
) *Ingestor {
	return &Ingestor{
		provider: provider,
		sessions: sessions,
		gates:    gates,
		log:      log,
	}
}

// Run starts the event ingestion loop. It blocks until ctx is cancelled.
func (ing *Ingestor) Run(ctx context.Context) {
	ing.log.Info("event ingestor starting")

	ch, err := ing.provider.StreamEvents(ctx)
	if err != nil {
		ing.log.Error("ingestor: failed to open event stream", "error", err)
		return
	}

	ing.log.Info("event ingestor running")
	for {
		select {
		case <-ctx.Done():
			ing.log.Info("event ingestor stopped")
			return
		case ev, ok := <-ch:
			if !ok {
				ing.log.Warn("ingestor: event stream closed")
				return
			}
			ing.handle(ctx, ev)
		}
	}
}

func (ing *Ingestor) handle(ctx context.Context, ev event.Event) {
	if ev.Type != event.TypeLPRDetected {
		return // only LPR events drive session state today
	}

	// Resolve the UniFi door ID to our internal gate UUID.
	unifiDoorID, _ := ev.Payload["unifi_door_id"].(string)
	if unifiDoorID == "" {
		ing.log.Warn("ingestor: lpr event missing unifi_door_id", "event_id", ev.ID)
		return
	}

	gate, err := ing.gates.GetByUnifiDoorID(ctx, unifiDoorID)
	if err != nil {
		ing.log.Warn("ingestor: gate not found for unifi_door_id",
			"unifi_door_id", unifiDoorID, "error", err)
		return
	}

	// Inject the resolved gate UUID into the payload before dispatching.
	ev.Payload["gate_id"] = gate.ID.String()

	if err := ing.sessions.HandleLPREvent(ctx, ev); err != nil {
		ing.log.Error("ingestor: handle lpr event failed",
			"event_id", ev.ID, "error", err)
	}
}
