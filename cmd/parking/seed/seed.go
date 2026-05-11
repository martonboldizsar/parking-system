package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"time"

	"parking-system/internal/config"
	"parking-system/internal/domain"
	"parking-system/internal/repository/postgres"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := run(); err != nil {
		slog.Default().Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer pool.Close()

	if err := postgres.Migrate(context.Background(), pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// Repos
	userRepo := postgres.NewUserRepo(pool)
	siteRepo := postgres.NewSiteRepo(pool)
	siteAuthRepo := postgres.NewSiteAuthorizationRepo(pool)
	siteManagerRepo := postgres.NewSiteManagerRepository(pool)
	vehicleRepo := postgres.NewVehicleRepo(pool)
	gateRepo := postgres.NewGateRepo(pool)
	invitationRepo := postgres.NewInvitationRepo(pool)
	bookingRepo := postgres.NewBookingRepo(pool)
	sessionRepo := postgres.NewSessionRepo(pool)
	auditRepo := postgres.NewAuditRepo(pool)

	// Shared password for seed users.
	password := "password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	type seedUser struct {
		Name  string
		Email string
		Role  domain.UserRole
	}

	type seedSite struct {
		Name        string
		Description string
		TotalSlots  int
	}

	users := []seedUser{
		{Name: "Admin", Email: "admin@example.com", Role: domain.RoleAdmin},
		{Name: "Manager One", Email: "manager1@example.com", Role: domain.RoleSiteManager},
		{Name: "Manager Two", Email: "manager2@example.com", Role: domain.RoleSiteManager},
		{Name: "Manager Three", Email: "manager3@example.com", Role: domain.RoleSiteManager},
		{Name: "Manager Four", Email: "manager4@example.com", Role: domain.RoleSiteManager},
		{Name: "Operator One", Email: "operator1@example.com", Role: domain.RoleOperator},
		{Name: "Operator Two", Email: "operator2@example.com", Role: domain.RoleOperator},
		{Name: "Operator Three", Email: "operator3@example.com", Role: domain.RoleOperator},
		{Name: "User One", Email: "user1@example.com", Role: domain.RoleUser},
		{Name: "User Two", Email: "user2@example.com", Role: domain.RoleUser},
		{Name: "User Three", Email: "user3@example.com", Role: domain.RoleUser},
		{Name: "User Four", Email: "user4@example.com", Role: domain.RoleUser},
		{Name: "Visitor One", Email: "visitor@example.com", Role: domain.RoleVisitor},
		{Name: "Visitor Two", Email: "visitor2@example.com", Role: domain.RoleVisitor},
	}

	sites := []seedSite{
		{Name: "Downtown Parking", Description: "Downtown parking lot", TotalSlots: 20},
		{Name: "Airport Parking", Description: "Airport short-term parking", TotalSlots: 50},
		{Name: "Harbor Parking", Description: "Harbor overflow parking", TotalSlots: 12},
		{Name: "Empty Lot", Description: "No gates/bookings for empty-state UI checks", TotalSlots: 0},
	}

	now := time.Now().UTC().Truncate(time.Minute)

	userIDs := make(map[string]uuid.UUID, len(users))
	for _, u := range users {
		id, ensureErr := ensureUser(ctx, pool, userRepo, u, string(hash), now)
		if ensureErr != nil {
			return ensureErr
		}
		userIDs[u.Email] = id
	}

	siteIDs := make(map[string]uuid.UUID, len(sites))
	for _, s := range sites {
		id, ensureErr := ensureSite(ctx, pool, siteRepo, s, now)
		if ensureErr != nil {
			return ensureErr
		}
		siteIDs[s.Name] = id
	}

	if err := clearPreviousSeedData(ctx, pool, userIDs, siteIDs); err != nil {
		return err
	}

	managerAssignments := map[string][]string{
		"manager1@example.com": {"Downtown Parking"},
		"manager2@example.com": {"Airport Parking"},
		"manager3@example.com": {"Downtown Parking", "Harbor Parking"},
	}
	for managerEmail, managedSites := range managerAssignments {
		for _, siteName := range managedSites {
			if err := siteManagerRepo.Grant(ctx, userIDs[managerEmail], siteIDs[siteName]); err != nil {
				return fmt.Errorf("grant site manager %s -> %s: %w", managerEmail, siteName, err)
			}
		}
	}

	siteAuthorizations := map[string][]string{
		"operator1@example.com": {"Downtown Parking"},
		"operator2@example.com": {"Airport Parking", "Harbor Parking"},
		"user1@example.com":     {"Downtown Parking"},
		"user2@example.com":     {"Airport Parking"},
		"user3@example.com":     {"Downtown Parking", "Airport Parking", "Harbor Parking"},
		"user4@example.com":     {},
	}
	for email, authorizedSites := range siteAuthorizations {
		for _, siteName := range authorizedSites {
			if err := siteAuthRepo.Grant(ctx, userIDs[email], siteIDs[siteName]); err != nil {
				return fmt.Errorf("grant site authorization %s -> %s: %w", email, siteName, err)
			}
		}
	}

	type gateSeed struct {
		Key      string
		SiteName string
		Name     string
		DoorID   string
		DeviceID string
		Dir      domain.GateDirection
		Status   domain.GateStatus
	}

	gates := []gateSeed{
		{Key: "dt-entry", SiteName: "Downtown Parking", Name: "Downtown Entry", DoorID: "SEED-DT-ENTRY", DeviceID: "SEED-DEVICE-DT", Dir: domain.DirectionEntry, Status: domain.GateStatusOnline},
		{Key: "dt-exit", SiteName: "Downtown Parking", Name: "Downtown Exit", DoorID: "SEED-DT-EXIT", DeviceID: "SEED-DEVICE-DT", Dir: domain.DirectionExit, Status: domain.GateStatusOnline},
		{Key: "ap-entry", SiteName: "Airport Parking", Name: "Airport Entry", DoorID: "SEED-AP-ENTRY", DeviceID: "SEED-DEVICE-AP", Dir: domain.DirectionEntry, Status: domain.GateStatusOnline},
		{Key: "ap-exit", SiteName: "Airport Parking", Name: "Airport Exit", DoorID: "SEED-AP-EXIT", DeviceID: "SEED-DEVICE-AP", Dir: domain.DirectionExit, Status: domain.GateStatusOffline},
		{Key: "hb-main", SiteName: "Harbor Parking", Name: "Harbor Main", DoorID: "SEED-HB-MAIN", DeviceID: "SEED-DEVICE-HB", Dir: domain.DirectionBoth, Status: domain.GateStatusUnknown},
	}

	gateIDs := make(map[string]uuid.UUID, len(gates))
	for _, g := range gates {
		id, ensureErr := ensureGate(ctx, gateRepo, g, siteIDs[g.SiteName], now)
		if ensureErr != nil {
			return ensureErr
		}
		gateIDs[g.Key] = id
		if err := gateRepo.UpdateStatus(ctx, id, g.Status); err != nil {
			return fmt.Errorf("update gate status %s: %w", g.DoorID, err)
		}
	}

	vehicleIDs := map[string]uuid.UUID{}
	upsertVehicle := func(key, plate string, ownerEmail *string) error {
		var ownerID *uuid.UUID
		if ownerEmail != nil {
			id := userIDs[*ownerEmail]
			ownerID = &id
		}
		v, upsertErr := vehicleRepo.Upsert(ctx, plate, ownerID)
		if upsertErr != nil {
			return fmt.Errorf("upsert vehicle %s: %w", plate, upsertErr)
		}
		vehicleIDs[key] = v.ID
		return nil
	}

	user1 := "user1@example.com"
	user2 := "user2@example.com"
	user3 := "user3@example.com"
	if err := upsertVehicle("u1-primary", "SEED-U1-111", &user1); err != nil {
		return err
	}
	if err := upsertVehicle("u1-secondary", "SEED-U1-222", &user1); err != nil {
		return err
	}
	if err := upsertVehicle("u2-primary", "SEED-U2-111", &user2); err != nil {
		return err
	}
	if err := upsertVehicle("u3-primary", "SEED-U3-111", &user3); err != nil {
		return err
	}
	user4 := "user4@example.com"
	if err := upsertVehicle("u4-primary", "SEED-U4-111", &user4); err != nil {
		return err
	}
	if err := upsertVehicle("visitor-inv", "SEED-VIS-INV", nil); err != nil {
		return err
	}
	if err := upsertVehicle("visitor-active", "SEED-VIS-ACT", nil); err != nil {
		return err
	}
	if err := upsertVehicle("visitor-future", "SEED-VIS-FUT", nil); err != nil {
		return err
	}

	invitationIDs := map[string]uuid.UUID{}
	createInvitation := func(key, siteName, inviterEmail, visitorName, visitorEmail, plate, token string, validFrom, validUntil time.Time, status domain.InvitationStatus) error {
		inv := &domain.Invitation{
			ID:           uuid.New(),
			SiteID:       siteIDs[siteName],
			InviterID:    userIDs[inviterEmail],
			VisitorName:  visitorName,
			VisitorEmail: visitorEmail,
			LicensePlate: plate,
			ValidFrom:    validFrom,
			ValidUntil:   validUntil,
			Token:        token,
			Status:       status,
			CreatedAt:    now,
		}
		if err := invitationRepo.Create(ctx, inv); err != nil {
			return fmt.Errorf("create invitation %s: %w", key, err)
		}
		invitationIDs[key] = inv.ID
		return nil
	}

	if err := createInvitation(
		"pending-dt",
		"Downtown Parking",
		"user1@example.com",
		"Visitor One",
		"visitor@example.com",
		"SEED-VIS-INV",
		"seed-inv-pending-dt",
		now.Add(1*time.Hour),
		now.Add(10*time.Hour),
		domain.InvitationPending,
	); err != nil {
		return err
	}
	if err := createInvitation(
		"accepted-ap",
		"Airport Parking",
		"manager2@example.com",
		"Visitor One",
		"visitor@example.com",
		"SEED-VIS-ACT",
		"seed-inv-accepted-ap",
		now.Add(-2*time.Hour),
		now.Add(8*time.Hour),
		domain.InvitationAccepted,
	); err != nil {
		return err
	}
	if err := createInvitation(
		"expired-hb",
		"Harbor Parking",
		"manager3@example.com",
		"Visitor Two",
		"visitor2@example.com",
		"SEED-VIS-EXP",
		"seed-inv-expired-hb",
		now.Add(-72*time.Hour),
		now.Add(-24*time.Hour),
		domain.InvitationExpired,
	); err != nil {
		return err
	}
	if err := createInvitation(
		"revoked-dt",
		"Downtown Parking",
		"admin@example.com",
		"Visitor Two",
		"visitor2@example.com",
		"SEED-VIS-REV",
		"seed-inv-revoked-dt",
		now.Add(3*time.Hour),
		now.Add(20*time.Hour),
		domain.InvitationRevoked,
	); err != nil {
		return err
	}
	if err := createInvitation(
		"future-empty",
		"Empty Lot",
		"admin@example.com",
		"Future Visitor",
		"future.visitor@example.com",
		"SEED-VIS-FUT",
		"seed-inv-future-empty",
		now.Add(48*time.Hour),
		now.Add(72*time.Hour),
		domain.InvitationPending,
	); err != nil {
		return err
	}
	if err := createInvitation(
		"accepted-dt",
		"Downtown Parking",
		"manager1@example.com",
		"Accepted Visitor",
		"accepted.visitor@example.com",
		"SEED-VIS-DTA",
		"seed-inv-accepted-dt",
		now.Add(-time.Hour),
		now.Add(6*time.Hour),
		domain.InvitationAccepted,
	); err != nil {
		return err
	}

	bookingIDs := map[string]uuid.UUID{}
	createBooking := func(key, siteName, vehicleKey, spotLabel string, startAt, endAt time.Time, status domain.BookingStatus, invitationKey *string) error {
		var invitationID *uuid.UUID
		if invitationKey != nil {
			id := invitationIDs[*invitationKey]
			invitationID = &id
		}
		b := &domain.Booking{
			ID:           uuid.New(),
			SiteID:       siteIDs[siteName],
			VehicleID:    vehicleIDs[vehicleKey],
			SpotLabel:    spotLabel,
			StartAt:      startAt,
			EndAt:        endAt,
			Status:       status,
			InvitationID: invitationID,
			CreatedAt:    now,
		}
		if err := bookingRepo.Create(ctx, b); err != nil {
			return fmt.Errorf("create booking %s: %w", key, err)
		}
		bookingIDs[key] = b.ID
		return nil
	}

	acceptedKey := "accepted-ap"
	if err := createBooking("confirmed-dt", "Downtown Parking", "u1-primary", "SEED-DT-A1", now.Add(30*time.Minute), now.Add(3*time.Hour), domain.BookingConfirmed, nil); err != nil {
		return err
	}
	if err := createBooking("cancelled-dt", "Downtown Parking", "u1-secondary", "SEED-DT-B2", now.Add(4*time.Hour), now.Add(6*time.Hour), domain.BookingCancelled, nil); err != nil {
		return err
	}
	if err := createBooking("confirmed-ap", "Airport Parking", "u2-primary", "SEED-AP-C3", now.Add(-1*time.Hour), now.Add(2*time.Hour), domain.BookingConfirmed, nil); err != nil {
		return err
	}
	if err := createBooking("completed-ap", "Airport Parking", "u3-primary", "SEED-AP-D4", now.Add(-9*time.Hour), now.Add(-6*time.Hour), domain.BookingCompleted, nil); err != nil {
		return err
	}
	if err := createBooking("no-show-hb", "Harbor Parking", "visitor-inv", "SEED-HB-E5", now.Add(-7*time.Hour), now.Add(-6*time.Hour), domain.BookingNoShow, nil); err != nil {
		return err
	}
	if err := createBooking("confirmed-inv-ap", "Airport Parking", "visitor-active", "SEED-AP-F6", now.Add(-30*time.Minute), now.Add(90*time.Minute), domain.BookingConfirmed, &acceptedKey); err != nil {
		return err
	}
	if err := createBooking("confirmed-empty-no-spot", "Empty Lot", "u4-primary", "", now.Add(2*time.Hour), now.Add(4*time.Hour), domain.BookingConfirmed, nil); err != nil {
		return err
	}
	acceptedDT := "accepted-dt"
	if err := createBooking("confirmed-inv-dt", "Downtown Parking", "visitor-future", "SEED-DT-G7", now.Add(90*time.Minute), now.Add(6*time.Hour), domain.BookingConfirmed, &acceptedDT); err != nil {
		return err
	}

	createSession := func(siteName, gateInKey, gateOutKey, vehicleKey string, bookingKey, invitationKey *string, entryAt time.Time, exitAt *time.Time, status domain.SessionStatus, source domain.SessionSource, idempotencyKey string) error {
		var bookingID *uuid.UUID
		if bookingKey != nil {
			id := bookingIDs[*bookingKey]
			bookingID = &id
		}
		var invitationID *uuid.UUID
		if invitationKey != nil {
			id := invitationIDs[*invitationKey]
			invitationID = &id
		}
		var exitGateID *uuid.UUID
		if gateOutKey != "" {
			id := gateIDs[gateOutKey]
			exitGateID = &id
		}

		s := &domain.ParkingSession{
			ID:             uuid.New(),
			SiteID:         siteIDs[siteName],
			EntryGateID:    gateIDs[gateInKey],
			ExitGateID:     exitGateID,
			VehicleID:      vehicleIDs[vehicleKey],
			BookingID:      bookingID,
			InvitationID:   invitationID,
			EntryAt:        entryAt,
			ExitAt:         exitAt,
			Status:         status,
			Source:         source,
			IdempotencyKey: idempotencyKey,
			CreatedAt:      now,
		}
		if err := sessionRepo.Create(ctx, s); err != nil {
			return fmt.Errorf("create session %s: %w", idempotencyKey, err)
		}
		return nil
	}

	confirmedAP := "confirmed-ap"
	confirmedInvAP := "confirmed-inv-ap"
	if err := createSession(
		"Airport Parking",
		"ap-entry",
		"",
		"u2-primary",
		&confirmedAP,
		nil,
		now.Add(-25*time.Minute),
		nil,
		domain.SessionActive,
		domain.SourceBooking,
		"seed:session:active:booking:airport",
	); err != nil {
		return err
	}
	if err := createSession(
		"Airport Parking",
		"ap-entry",
		"",
		"visitor-active",
		&confirmedInvAP,
		&acceptedKey,
		now.Add(-10*time.Minute),
		nil,
		domain.SessionActive,
		domain.SourceLPR,
		"seed:session:active:lpr:airport",
	); err != nil {
		return err
	}

	exitAt1 := now.Add(-2 * time.Hour)
	completedAP := "completed-ap"
	if err := createSession(
		"Airport Parking",
		"ap-entry",
		"ap-exit",
		"u3-primary",
		&completedAP,
		nil,
		now.Add(-5*time.Hour),
		&exitAt1,
		domain.SessionCompleted,
		domain.SourceManual,
		"seed:session:completed:manual:airport",
	); err != nil {
		return err
	}

	exitAt2 := now.Add(-40 * time.Minute)
	confirmedDT := "confirmed-dt"
	if err := createSession(
		"Downtown Parking",
		"dt-entry",
		"dt-exit",
		"u1-primary",
		&confirmedDT,
		nil,
		now.Add(-3*time.Hour),
		&exitAt2,
		domain.SessionCompleted,
		domain.SourceBooking,
		"seed:session:completed:booking:downtown",
	); err != nil {
		return err
	}

	if err := createSession(
		"Harbor Parking",
		"hb-main",
		"",
		"visitor-inv",
		nil,
		nil,
		now.Add(-15*time.Minute),
		nil,
		domain.SessionActive,
		domain.SourceManual,
		"seed:session:active:manual:harbor",
	); err != nil {
		return err
	}

	exitAt3 := now.Add(-75 * time.Minute)
	if err := createSession(
		"Downtown Parking",
		"dt-entry",
		"dt-exit",
		"u1-secondary",
		nil,
		nil,
		now.Add(-4*time.Hour),
		&exitAt3,
		domain.SessionCompleted,
		domain.SourceLPR,
		"seed:session:completed:lpr:downtown",
	); err != nil {
		return err
	}

	auditEntries := []struct {
		EntityType   string
		EntityID     uuid.UUID
		EventType    string
		ActorEmail   *string
		ActorType    domain.AuditActorType
		Payload      map[string]any
		OccurredAt   time.Time
		SourceSystem string
	}{
		{EntityType: "site", EntityID: siteIDs["Downtown Parking"], EventType: "capacity.updated", ActorEmail: strPtr("admin@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"total_slots": 20}, OccurredAt: now.Add(-20 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "booking", EntityID: bookingIDs["confirmed-dt"], EventType: "booking.created", ActorEmail: strPtr("user1@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"spot_label": "SEED-DT-A1"}, OccurredAt: now.Add(-18 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "booking", EntityID: bookingIDs["cancelled-dt"], EventType: "booking.cancelled", ActorEmail: strPtr("user1@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"reason": "manual_test"}, OccurredAt: now.Add(-16 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "invitation", EntityID: invitationIDs["pending-dt"], EventType: "invitation.created", ActorEmail: strPtr("user1@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"visitor": "visitor@example.com"}, OccurredAt: now.Add(-14 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "session", EntityID: bookingIDs["confirmed-ap"], EventType: "session.started", ActorEmail: nil, ActorType: domain.ActorSystem, Payload: map[string]any{"source": "lpr"}, OccurredAt: now.Add(-10 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "gate", EntityID: gateIDs["ap-entry"], EventType: "gate.unlocked", ActorEmail: strPtr("operator2@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"reason": "seed:operator_test"}, OccurredAt: now.Add(-8 * time.Minute), SourceSystem: "seed-script"},
		{EntityType: "invitation", EntityID: invitationIDs["revoked-dt"], EventType: "invitation.revoked", ActorEmail: strPtr("admin@example.com"), ActorType: domain.ActorUser, Payload: map[string]any{"visitor": "visitor2@example.com"}, OccurredAt: now.Add(-4 * time.Minute), SourceSystem: "seed-script"},
	}

	for _, e := range auditEntries {
		var actorID *uuid.UUID
		if e.ActorEmail != nil {
			id := userIDs[*e.ActorEmail]
			actorID = &id
		}
		audit := &domain.AuditEvent{
			ID:           uuid.New(),
			EntityType:   e.EntityType,
			EntityID:     e.EntityID,
			EventType:    e.EventType,
			ActorID:      actorID,
			ActorType:    e.ActorType,
			Payload:      e.Payload,
			OccurredAt:   e.OccurredAt,
			SourceSystem: e.SourceSystem,
		}
		if err := auditRepo.Append(ctx, audit); err != nil {
			return fmt.Errorf("append audit %s: %w", e.EventType, err)
		}
	}

	fmt.Println("\n=== Seed Complete ===")
	fmt.Println("\nCredentials (all password: password)")
	roles := map[domain.UserRole][]string{}
	for _, u := range users {
		roles[u.Role] = append(roles[u.Role], u.Email)
	}
	orderedRoles := []domain.UserRole{domain.RoleAdmin, domain.RoleSiteManager, domain.RoleOperator, domain.RoleUser, domain.RoleVisitor}
	for _, role := range orderedRoles {
		emails := roles[role]
		sort.Strings(emails)
		fmt.Printf("  %-12s %v\n", role+":", emails)
	}

	fmt.Println("\nSites")
	for _, s := range sites {
		fmt.Printf("  - %s (%d slots) id=%s\n", s.Name, s.TotalSlots, siteIDs[s.Name])
	}

	fmt.Println("\nCoverage Included")
	fmt.Println("  - Role matrix across admin/site_manager/operator/user/visitor including unassigned operator/user/manager accounts")
	fmt.Println("  - Site manager assignments: single-site and multi-site")
	fmt.Println("  - Site authorizations: none/single/multi-site combinations")
	fmt.Println("  - Empty-state site with zero slots and no gates")
	fmt.Println("  - Gates with online/offline/unknown status")
	fmt.Println("  - Invitations in pending/accepted/expired/revoked status")
	fmt.Println("  - Invitation windows covering active, future, and expired cases")
	fmt.Println("  - Bookings in confirmed/cancelled/completed/no_show status")
	fmt.Println("  - Booking edge cases including invitation-linked and empty spot label")
	fmt.Println("  - Sessions in active/completed with booking/manual/lpr sources")
	fmt.Println("  - Audit events spanning multiple entity/event types")

	return nil
}

func ensureUser(
	ctx context.Context,
	pool postgres.DBTX,
	repo *postgres.UserRepo,
	u struct {
		Name  string
		Email string
		Role  domain.UserRole
	},
	passwordHash string,
	now time.Time,
) (uuid.UUID, error) {
	existing, err := repo.GetByEmail(ctx, u.Email)
	if err == nil {
		_, updateErr := pool.Exec(ctx,
			`UPDATE users SET name=$1, role=$2, password_hash=$3 WHERE id=$4`,
			u.Name, string(u.Role), passwordHash, existing.ID,
		)
		if updateErr != nil {
			return uuid.Nil, fmt.Errorf("update user %s: %w", u.Email, updateErr)
		}
		fmt.Printf("✓ User exists: %s (role: %s)\n", u.Email, u.Role)
		return existing.ID, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return uuid.Nil, fmt.Errorf("get user %s: %w", u.Email, err)
	}

	created := &domain.User{
		ID:           uuid.New(),
		Name:         u.Name,
		Email:        u.Email,
		Role:         u.Role,
		PasswordHash: passwordHash,
		CreatedAt:    now,
	}
	if createErr := repo.Create(ctx, created); createErr != nil {
		return uuid.Nil, fmt.Errorf("create user %s: %w", u.Email, createErr)
	}
	fmt.Printf("✓ Created user: %s (role: %s)\n", u.Email, u.Role)
	return created.ID, nil
}

func ensureSite(
	ctx context.Context,
	pool postgres.DBTX,
	repo *postgres.SiteRepo,
	s struct {
		Name        string
		Description string
		TotalSlots  int
	},
	now time.Time,
) (uuid.UUID, error) {
	allSites, err := repo.List(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("list sites: %w", err)
	}
	for _, existing := range allSites {
		if existing.Name == s.Name {
			_, updateErr := pool.Exec(ctx,
				`UPDATE sites SET description=$1, total_slots=$2 WHERE id=$3`,
				s.Description, s.TotalSlots, existing.ID,
			)
			if updateErr != nil {
				return uuid.Nil, fmt.Errorf("update site %s: %w", s.Name, updateErr)
			}
			fmt.Printf("✓ Site exists: %s\n", s.Name)
			return existing.ID, nil
		}
	}

	created := &domain.Site{
		ID:          uuid.New(),
		Name:        s.Name,
		Description: s.Description,
		TotalSlots:  s.TotalSlots,
		CreatedAt:   now,
	}
	if err := repo.Create(ctx, created); err != nil {
		return uuid.Nil, fmt.Errorf("create site %s: %w", s.Name, err)
	}
	fmt.Printf("✓ Created site: %s (%d slots)\n", s.Name, s.TotalSlots)
	return created.ID, nil
}

func ensureGate(
	ctx context.Context,
	repo *postgres.GateRepo,
	g struct {
		Key      string
		SiteName string
		Name     string
		DoorID   string
		DeviceID string
		Dir      domain.GateDirection
		Status   domain.GateStatus
	},
	siteID uuid.UUID,
	now time.Time,
) (uuid.UUID, error) {
	existing, err := repo.GetByUnifiDoorID(ctx, g.DoorID)
	if err == nil {
		fmt.Printf("✓ Gate exists: %s\n", g.DoorID)
		return existing.ID, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return uuid.Nil, fmt.Errorf("get gate by door id %s: %w", g.DoorID, err)
	}

	created := &domain.Gate{
		ID:            uuid.New(),
		SiteID:        siteID,
		Name:          g.Name,
		UnifiDeviceID: g.DeviceID,
		UnifiDoorID:   g.DoorID,
		Direction:     g.Dir,
		Status:        g.Status,
		CreatedAt:     now,
	}
	if err := repo.Create(ctx, created); err != nil {
		return uuid.Nil, fmt.Errorf("create gate %s: %w", g.DoorID, err)
	}
	fmt.Printf("✓ Created gate: %s\n", g.DoorID)
	return created.ID, nil
}

func clearPreviousSeedData(ctx context.Context, pool postgres.DBTX, userIDs map[string]uuid.UUID, siteIDs map[string]uuid.UUID) error {
	userIDList := make([]uuid.UUID, 0, len(userIDs))
	for _, id := range userIDs {
		userIDList = append(userIDList, id)
	}
	siteIDList := make([]uuid.UUID, 0, len(siteIDs))
	for _, id := range siteIDs {
		siteIDList = append(siteIDList, id)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM audit_events WHERE source_system = 'seed-script'`); err != nil {
		return fmt.Errorf("cleanup audit events: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM gate_actions WHERE reason LIKE 'seed:%'`); err != nil {
		return fmt.Errorf("cleanup gate actions: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM parking_sessions WHERE idempotency_key LIKE 'seed:%'`); err != nil {
		return fmt.Errorf("cleanup parking sessions: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM bookings WHERE spot_label LIKE 'SEED-%'`); err != nil {
		return fmt.Errorf("cleanup bookings by spot label: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM invitations WHERE token LIKE 'seed-%' OR license_plate LIKE 'SEED-%'`); err != nil {
		return fmt.Errorf("cleanup invitations: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM vehicles WHERE license_plate LIKE 'SEED-%'`); err != nil {
		return fmt.Errorf("cleanup vehicles: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM gates WHERE unifi_door_id LIKE 'SEED-%'`); err != nil {
		return fmt.Errorf("cleanup gates: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM site_managerS WHERE user_id = ANY($1) AND site_id = ANY($2)`, userIDList, siteIDList); err != nil {
		return fmt.Errorf("cleanup site managers: %w", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM site_authorizations WHERE user_id = ANY($1) AND site_id = ANY($2)`, userIDList, siteIDList); err != nil {
		return fmt.Errorf("cleanup site authorizations: %w", err)
	}

	return nil
}

func strPtr(s string) *string { return &s }
