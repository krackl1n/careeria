package domain

import "errors"

var (
	ErrInvalid            = errors.New("invalid communication data")
	ErrNotFound           = errors.New("communication resource not found")
	ErrAlreadyExists      = errors.New("communication resource already exists")
	ErrConflict           = errors.New("communication version changed")
	ErrForbidden          = errors.New("communication action forbidden")
	ErrState              = errors.New("communication operation is not allowed in current state")
	ErrDirectComposition  = errors.New("direct conversation composition is fixed")
	ErrParticipantRemoved = errors.New("removed participant cannot rejoin")
	ErrLastOwner          = errors.New("conversation must retain an active owner")
	ErrLimit              = errors.New("communication limit exceeded")
	ErrBeforeMembership   = errors.New("message precedes participant visibility boundary")
	ErrEditExpired        = errors.New("message edit window expired")
	ErrOperationReused    = errors.New("communication operation reused with different attributes")
	ErrAttachmentsPending = errors.New("message file bindings are not confirmed")
	ErrLeaseLost          = errors.New("attachment cleanup lease lost")
)
