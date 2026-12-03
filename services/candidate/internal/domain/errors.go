package domain

import "errors"

var (
	ErrUnauthenticated     = errors.New("candidate actor is required")
	ErrIdempotencyConflict = errors.New("candidate operation key reused with different input")
	ErrDependency          = errors.New("candidate dependency unavailable")

	ErrTransactionRequired = errors.New("candidate transaction is required")
	ErrInvalid             = errors.New("invalid candidate data")
	ErrConflict            = errors.New("candidate version conflict")
	ErrState               = errors.New("invalid candidate state")
	ErrNotFound            = errors.New("candidate resource not found")
)
