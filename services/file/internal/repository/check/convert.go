package check

import (
	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
)

func toDomain(m row) *domain.Check {
	return &domain.Check{
		ID:              m.ID,
		FileID:          m.FileID,
		OperationID:     m.OperationID,
		Type:            domain.Type(m.Type),
		ObjectVersionID: m.ObjectVersionID,
		Status:          domain.Status(m.Status),
		ResultCode:      m.ResultCode.String,
		CreatedAt:       m.CreatedAt.UTC(),
		StartedAt:       m.StartedAt.Time.UTC(),
		CompletedAt:     m.CompletedAt.Time.UTC()}
}
