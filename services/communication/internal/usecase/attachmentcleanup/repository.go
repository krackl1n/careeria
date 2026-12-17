package attachmentcleanup

import (
	"context"
	"time"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
)

type JobRepository interface {
	LockDue(context.Context, time.Time, int) ([]*attachmentcleanup.Job, error)
	LockExpired(context.Context, time.Time, int) ([]*attachmentcleanup.Job, error)
	UpdateMany(context.Context, []*attachmentcleanup.Job, []int64) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}
