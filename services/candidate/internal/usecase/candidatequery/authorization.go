package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type Access interface {
	Check(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, profile.Permission) (bool, error)
	Readable(context.Context, uuid.UUID, uuid.UUID) (bool, error)
}
