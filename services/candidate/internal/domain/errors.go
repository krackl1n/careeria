package domain

import (
	"fmt"

	"github.com/krackl1n/careeria/apperr"
)

var (
	ErrUnauthenticated     = apperr.New(apperr.TypeUnauthorized, "candidate_actor_required", "authenticated principal is required", nil)
	ErrIdempotencyConflict = apperr.New(apperr.TypeAlreadyExists, "candidate_operation_reused", "operation key reused with different input", nil)
	ErrDependency          = apperr.New(apperr.TypeUnavailable, "candidate_dependency_unavailable", "candidate dependency unavailable", nil)
	ErrTransactionRequired = apperr.New(apperr.TypeInternal, "candidate_transaction_required", "transaction is required", nil)
	ErrInvalid             = apperr.New(apperr.TypeInvalidArgument, "candidate_invalid_input", "invalid candidate data", nil)
	ErrConflict            = apperr.New(apperr.TypeAborted, "candidate_version_conflict", "candidate version conflict", nil)
	ErrAlreadyExists       = apperr.New(apperr.TypeAlreadyExists, "candidate_already_exists", "candidate resource already exists", nil)
	ErrState               = apperr.New(apperr.TypeConflict, "candidate_invalid_state", "operation is not allowed in current candidate state", nil)
	ErrNotFound            = apperr.New(apperr.TypeNotFound, "candidate_not_found", "candidate resource not found", nil)
)

func MatchFingerprint(stored, actual string) error {
	if stored != actual {
		return fmt.Errorf("%w: creation fingerprint differs", ErrIdempotencyConflict)
	}
	return nil
}
