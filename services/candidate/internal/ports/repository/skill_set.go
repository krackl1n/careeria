package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

// SkillSet owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type SkillSet interface {
	Get(context.Context, uuid.UUID) (*skillset.SkillSet, error)
	Create(context.Context, *skillset.SkillSet) error
	Update(context.Context, *skillset.SkillSet, int64) error
}
