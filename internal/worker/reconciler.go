package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"parking-system/internal/domain"
	"parking-system/internal/repository"
	"parking-system/internal/repository/postgres"
)

// Reconciler periodically:
//   - Marks confirmed bookings as no_show when their EndAt has passed without a session.
//   - Flags active sessions older than staleSessionAge as completed (possible missed exit event).
type Reconciler struct {
	db              *pgxpool.Pool
	sessions        repository.SessionRepository
	bookings        repository.BookingRepository
	staleSessionAge time.Duration
	interval        time.Duration
	log             *slog.Logger
}

// NewReconciler creates a new Reconciler worker.
func NewReconciler(
	db *pgxpool.Pool,
	sessions repository.SessionRepository,
	bookings repository.BookingRepository,
	staleSessionAge time.Duration,
	log *slog.Logger,
) *Reconciler {
	return &Reconciler{
		db:              db,
		sessions:        sessions,
		bookings:        bookings,
		staleSessionAge: staleSessionAge,
		interval:        5 * time.Minute,
		log:             log,
	}
}

// Run starts the reconciler loop. It blocks until ctx is cancelled.
func (rec *Reconciler) Run(ctx context.Context) {
	rec.log.Info("reconciler started", "interval", rec.interval)
	ticker := time.NewTicker(rec.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			rec.log.Info("reconciler stopped")
			return
		case <-ticker.C:
			rec.reconcile(ctx)
		}
	}
}

func (rec *Reconciler) reconcile(ctx context.Context) {
	rec.expireBookings(ctx)
	rec.flagStaleSessions(ctx)
}

func (rec *Reconciler) expireBookings(ctx context.Context) {
	expired, err := rec.bookings.ListExpiredConfirmed(ctx, time.Now().UTC())
	if err != nil {
		rec.log.Error("reconciler: list expired bookings", "error", err)
		return
	}
	for _, b := range expired {
		if err := rec.bookings.UpdateStatus(ctx, b.ID, domain.BookingNoShow); err != nil {
			rec.log.Error("reconciler: mark booking no_show", "booking_id", b.ID, "error", err)
		} else {
			rec.log.Info("reconciler: booking marked no_show", "booking_id", b.ID)
		}
	}
}

func (rec *Reconciler) flagStaleSessions(ctx context.Context) {
	cutoff := time.Now().UTC().Add(-rec.staleSessionAge)
	staleSessions, err := rec.sessions.ListStaleSessions(ctx, cutoff)
	if err != nil {
		rec.log.Error("reconciler: list stale sessions", "error", err)
		return
	}
	for _, sess := range staleSessions {
		if err := postgres.WithTx(ctx, rec.db, func(tx pgx.Tx) error {
			txSessions := postgres.NewSessionRepo(tx)
			now := time.Now().UTC()
			sess.Status = domain.SessionCompleted
			sess.ExitAt = &now
			return txSessions.Update(ctx, sess)
		}); err != nil {
			rec.log.Error("reconciler: close stale session", "session_id", sess.ID, "error", err)
			continue
		}
		rec.log.Warn("reconciler: stale session closed",
			"session_id", sess.ID, "vehicle_id", sess.VehicleID, "entry_at", sess.EntryAt)
	}
}
