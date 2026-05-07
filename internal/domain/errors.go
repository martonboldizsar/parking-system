package domain

import "errors"

var (
	ErrNotFound             = errors.New("not found")
	ErrConflict             = errors.New("conflict")
	ErrSessionAlreadyActive = errors.New("vehicle already has an active session")
	ErrBookingOverlap       = errors.New("booking overlaps with an existing confirmed booking")
	ErrInvitationExpired    = errors.New("invitation has expired")
	ErrInvitationRevoked    = errors.New("invitation has been revoked")
	ErrInvitationInvalid    = errors.New("invitation token is invalid")
	ErrGateUnreachable      = errors.New("gate is not reachable")
	ErrDuplicateEvent       = errors.New("event already processed (duplicate idempotency key)")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrForbidden            = errors.New("forbidden")
	ErrInvalidInput         = errors.New("invalid input")
)
