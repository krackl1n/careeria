package service

import (
	"context"
)

type ResumeCleanup interface {
	RunBatch(ctx context.Context) error
}
