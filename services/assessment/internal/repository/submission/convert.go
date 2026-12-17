package submission

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func toDomain(m row) (*domain.Submission, error) {
	var execution, memory *int64
	if m.ExecutionTime.Valid {
		execution = &m.ExecutionTime.Int64
	}

	if m.PeakMemory.Valid {
		memory = &m.PeakMemory.Int64
	}

	metrics, err := domain.NewMetrics(execution, memory)
	if err != nil {
		return nil, fmt.Errorf("submission metrics decode: %w", repository.ErrInvalid)
	}

	entity := &domain.Submission{
		ID:                m.ID,
		RevisionID:        m.RevisionID,
		SessionID:         m.SessionID,
		TaskID:            m.TaskID,
		Language:          m.Language,
		SourceCode:        m.SourceCode,
		Status:            domain.Status(m.Status),
		RunnerOperationID: m.RunnerOperationID,
		Version:           m.Version,
		CreatedAt:         m.CreatedAt.UTC(),
		UpdatedAt:         m.UpdatedAt.UTC(),
		Metrics:           metrics,
	}

	return entity, nil
}
