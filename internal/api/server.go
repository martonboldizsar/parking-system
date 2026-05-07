// Package api wires together all HTTP handlers and the chi router.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"parking-system/internal/api/middleware"
	"parking-system/internal/config"
	"parking-system/internal/domain"
	"parking-system/internal/repository"
	"parking-system/internal/service"

	"github.com/go-chi/chi/v5"
	chimid "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// Services is the set of service dependencies injected into every handler.
type Services struct {
	Auth        service.AuthService
	Sites       service.SiteService
	Sessions    service.SessionService
	Bookings    service.BookingService
	Invitations service.InvitationService
	Gates       service.GateService
	Audit       service.AuditService
	// Simulator is optional. When non-nil (noop mode only), dev simulation
	// endpoints are registered at /api/v1/dev/simulate/*.
	Simulator LPRSimulator
}

// LPRSimulator is implemented by *noop.Adapter and allows injecting fake LPR events.
type LPRSimulator interface {
	SendLPR(plate, direction, unifiDoorID string)
}

// NewRouter builds and returns the chi router with all routes registered.
func NewRouter(cfg *config.Config, svc Services, log *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(chimid.Recoverer)
	r.Use(middleware.RequestLogging(log))

	// Public endpoints
	r.Get("/health", healthHandler)
	r.Post("/api/v1/auth/login", loginHandler(svc.Auth))
	r.Get("/api/v1/invitations/accept/{token}", acceptInvitationHandler(svc.Invitations))

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.JWTSecret))

		// Sites
		r.Get("/api/v1/sites", listSitesHandler(svc.Sites))
		r.Post("/api/v1/sites", createSiteHandler(svc.Sites))
		r.Get("/api/v1/sites/{id}", getSiteHandler(svc.Sites))

		// Sessions
		r.Get("/api/v1/sessions", listSessionsHandler(svc.Sessions))
		r.Post("/api/v1/sessions", startSessionHandler(svc.Sessions))
		r.Get("/api/v1/sessions/{id}", getSessionHandler(svc.Sessions))
		r.Patch("/api/v1/sessions/{id}/end", endSessionHandler(svc.Sessions))

		// Bookings
		r.Get("/api/v1/bookings", listBookingsHandler(svc.Bookings))
		r.Post("/api/v1/bookings", createBookingHandler(svc.Bookings))
		r.Get("/api/v1/bookings/{id}", getBookingHandler(svc.Bookings))
		r.Delete("/api/v1/bookings/{id}", cancelBookingHandler(svc.Bookings))

		// Invitations
		r.Get("/api/v1/invitations", listInvitationsHandler(svc.Invitations))
		r.Post("/api/v1/invitations", createInvitationHandler(svc.Invitations))
		r.Get("/api/v1/invitations/{id}", getInvitationHandler(svc.Invitations))
		r.Delete("/api/v1/invitations/{id}", revokeInvitationHandler(svc.Invitations))

		// Gates
		r.Get("/api/v1/gates", listGatesHandler(svc.Gates))
		r.Post("/api/v1/gates", createGateHandler(svc.Gates))
		r.Get("/api/v1/gates/{id}", getGateHandler(svc.Gates))
		r.Post("/api/v1/gates/{id}/unlock", unlockGateHandler(svc.Gates))

		// Audit
		r.Get("/api/v1/audit", listAuditHandler(svc.Audit))

		// Admin only
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(string(domain.RoleAdmin)))
			r.Post("/api/v1/auth/users", createUserHandler(svc.Auth))
		})
	})

	// Dev simulation endpoints — only registered when a Simulator is provided (noop mode).
	if svc.Simulator != nil {
		log.Warn("dev simulation endpoints enabled — DO NOT use in production",
			"prefix", "/api/v1/dev")
		r.Post("/api/v1/dev/simulate/lpr", simulateLPRHandler(svc.Simulator))
	}

	return r
}

// ── helpers ──────────────────────────────

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func actorID(r *http.Request) uuid.UUID {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return uuid.Nil
	}
	rawSub, ok := claims["sub"]
	if !ok {
		return uuid.Nil
	}

	var sub string
	switch v := rawSub.(type) {
	case string:
		sub = v
	case []byte:
		sub = string(v)
	default:
		sub = fmt.Sprint(v)
	}

	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func httpStatusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrSessionAlreadyActive),
		errors.Is(err, domain.ErrBookingOverlap):
		return http.StatusConflict
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrInvitationInvalid):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrInvitationExpired),
		errors.Is(err, domain.ErrInvitationRevoked):
		return http.StatusGone
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrGateUnreachable):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

// ── health ────────────────────────────────

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── auth ──────────────────────────────────

func loginHandler(auth service.AuthService) http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, user, err := auth.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
	}
}

func createUserHandler(auth service.AuthService) http.HandlerFunc {
	type request struct {
		Name     string          `json:"name"`
		Email    string          `json:"email"`
		Password string          `json:"password"`
		Role     domain.UserRole `json:"role"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		user, err := auth.CreateUser(r.Context(), req.Name, req.Email, req.Password, req.Role)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, user)
	}
}

// ── sites ─────────────────────────────────

func listSitesHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := sites.ListSites(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func getSiteHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		site, err := sites.GetSite(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, site)
	}
}

func createSiteHandler(sites service.SiteService) http.HandlerFunc {
	type request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			writeError(w, http.StatusUnprocessableEntity, "name is required")
			return
		}
		site, err := sites.CreateSite(r.Context(), req.Name, req.Description)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, site)
	}
}

// ── sessions ──────────────────────────────

func listSessionsHandler(sessions service.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := sessions.ListSessions(r.Context(), repository.SessionFilter{Limit: 50})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func startSessionHandler(sessions service.SessionService) http.HandlerFunc {
	type request struct {
		LicensePlate string    `json:"license_plate"`
		EntryGateID  uuid.UUID `json:"entry_gate_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		sess, err := sessions.StartSession(r.Context(), service.StartSessionRequest{
			LicensePlate: req.LicensePlate,
			EntryGateID:  req.EntryGateID,
			Source:       domain.SourceManual,
			ActorID:      actorID(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, sess)
	}
}

func getSessionHandler(sessions service.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		sess, err := sessions.GetSession(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sess)
	}
}

func endSessionHandler(sessions service.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		sess, err := sessions.EndSession(r.Context(), id, actorID(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sess)
	}
}

// ── bookings ──────────────────────────────

func listBookingsHandler(bookings service.BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := bookings.ListBookings(r.Context(), repository.BookingFilter{Limit: 50})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func createBookingHandler(bookings service.BookingService) http.HandlerFunc {
	type request struct {
		VehicleID uuid.UUID `json:"vehicle_id"`
		SiteID    uuid.UUID `json:"site_id"`
		SpotLabel string    `json:"spot_label"`
		StartAt   time.Time `json:"start_at"`
		EndAt     time.Time `json:"end_at"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		b, err := bookings.CreateBooking(r.Context(), service.CreateBookingRequest{
			VehicleID: req.VehicleID,
			SiteID:    req.SiteID,
			SpotLabel: req.SpotLabel,
			StartAt:   req.StartAt,
			EndAt:     req.EndAt,
			ActorID:   actorID(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, b)
	}
}

func getBookingHandler(bookings service.BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		b, err := bookings.GetBooking(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, b)
	}
}

func cancelBookingHandler(bookings service.BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := bookings.CancelBooking(r.Context(), id, actorID(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ── invitations ───────────────────────────

func listInvitationsHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := invitations.ListInvitations(r.Context(), repository.InvitationFilter{Limit: 50})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func createInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	type request struct {
		LicensePlate string    `json:"license_plate"`
		SiteID       uuid.UUID `json:"site_id"`
		ValidFrom    time.Time `json:"valid_from"`
		ValidUntil   time.Time `json:"valid_until"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		inv, err := invitations.CreateInvitation(r.Context(), service.CreateInvitationRequest{
			LicensePlate: req.LicensePlate,
			SiteID:       req.SiteID,
			ValidFrom:    req.ValidFrom,
			ValidUntil:   req.ValidUntil,
			ActorID:      actorID(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, inv)
	}
}

func getInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		inv, err := invitations.GetInvitation(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, inv)
	}
}

func revokeInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := invitations.RevokeInvitation(r.Context(), id, actorID(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func acceptInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := chi.URLParam(r, "token")
		inv, err := invitations.AcceptInvitation(r.Context(), token)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, inv)
	}
}

// ── gates ─────────────────────────────────

func createGateHandler(gates service.GateService) http.HandlerFunc {
	type request struct {
		SiteID        uuid.UUID            `json:"site_id"`
		Name          string               `json:"name"`
		UnifiDeviceID string               `json:"unifi_device_id"`
		UnifiDoorID   string               `json:"unifi_door_id"`
		Direction     domain.GateDirection `json:"direction"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" || req.UnifiDoorID == "" || req.SiteID == uuid.Nil {
			writeError(w, http.StatusUnprocessableEntity, "site_id, name and unifi_door_id are required")
			return
		}
		if req.Direction == "" {
			req.Direction = domain.DirectionBoth
		}
		gate, err := gates.CreateGate(r.Context(), req.SiteID, req.Name, req.UnifiDeviceID, req.UnifiDoorID, req.Direction)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, gate)
	}
}

func listGatesHandler(gates service.GateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteIDStr := r.URL.Query().Get("site_id")
		siteID, err := parseUUID(siteIDStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "site_id query param required")
			return
		}
		list, err := gates.ListGates(r.Context(), siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func getGateHandler(gates service.GateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		gate, err := gates.GetGate(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, gate)
	}
}

func unlockGateHandler(gates service.GateService) http.HandlerFunc {
	type request struct {
		Reason string `json:"reason"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req request
		_ = json.NewDecoder(r.Body).Decode(&req)
		action, err := gates.UnlockGate(r.Context(), id, actorID(r), req.Reason)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, action)
	}
}

// ── audit ─────────────────────────────────

func listAuditHandler(audit service.AuditService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := audit.List(r.Context(), repository.AuditFilter{Limit: 100})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// ── dev simulation ────────────────────────

// simulateLPRHandler injects a fake LPR event through the noop adapter,
// causing the full session pipeline (vehicle upsert → active-session check →
// booking linkage → session create/close) to execute as if a real camera fired.
//
// POST /api/v1/dev/simulate/lpr
//
//	{
//	  "license_plate": "ABC-123",
//	  "direction":     "entry",        // "entry" | "exit"
//	  "unifi_door_id": "<uuid or any>" // must match a gate.unifi_door_id row in DB
//	}
func simulateLPRHandler(sim LPRSimulator) http.HandlerFunc {
	type request struct {
		LicensePlate string `json:"license_plate"`
		Direction    string `json:"direction"`
		UnifiDoorID  string `json:"unifi_door_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.LicensePlate == "" {
			writeError(w, http.StatusUnprocessableEntity, "license_plate is required")
			return
		}
		if req.Direction != "entry" && req.Direction != "exit" {
			writeError(w, http.StatusUnprocessableEntity, `direction must be "entry" or "exit"`)
			return
		}
		if req.UnifiDoorID == "" {
			writeError(w, http.StatusUnprocessableEntity, "unifi_door_id is required")
			return
		}

		sim.SendLPR(req.LicensePlate, req.Direction, req.UnifiDoorID)
		writeJSON(w, http.StatusAccepted, map[string]string{
			"status":        "queued",
			"license_plate": req.LicensePlate,
			"direction":     req.Direction,
			"unifi_door_id": req.UnifiDoorID,
		})
	}
}
