package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

// ResumePreference owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type ResumePreference interface {
	Get(context.Context, uuid.UUID) (*resumepreference.Preference, error)
	Create(context.Context, *resumepreference.Preference) error
	Update(context.Context, *resumepreference.Preference, int64) error
}
