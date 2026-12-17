package domain

import "errors"

var (
	ErrNotFound               = errors.New("company resource not found")
	ErrAlreadyExists          = errors.New("company resource already exists")
	ErrInvalid                = errors.New("invalid company data")
	ErrVersionConflict        = errors.New("aggregate version changed")
	ErrState                  = errors.New("operation is not allowed in the current state")
	ErrForbidden              = errors.New("actor cannot perform this action")
	ErrLastOwner              = errors.New("company must retain an active owner")
	ErrOwnershipGrantRequired = errors.New("ownership requires a separate grant")
	ErrExpired                = errors.New("invitation has expired")
	ErrNotExpired             = errors.New("invitation has not expired")
	ErrStaleVerification      = errors.New("verification no longer matches the current company submission")
)
