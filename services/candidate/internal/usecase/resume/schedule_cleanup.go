package resume

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) scheduleCleanup(ctx context.Context, candidateID uuid.UUID, v resumeversion.State, override *uuid.UUID, reason string) error {
	fileID := v.FileID
	if override != nil {
		fileID = override
	}
	return s.deps.Cleanup.Enqueue(ctx, resumecleanup.Job{ID: uuid.NewSHA1(v.ID, []byte("cleanup-job")), OperationID: uuid.NewSHA1(v.ID, []byte("cleanup-release")), ResumeVersionID: v.ID, UploadOperationID: v.OperationID, FileID: fileID, Reason: reason, CreatedAt: s.deps.Core.Now()})
}
