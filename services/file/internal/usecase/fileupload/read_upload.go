package fileupload

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) readUpload(ctx context.Context, id uuid.UUID) (readmodel.Upload, error) {
	session, err := s.sessions.GetByID(ctx, id)
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("read upload session", err)
	}
	f, err := s.files.GetByID(ctx, session.FileID)
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("read upload file", err)
	}
	b, err := s.bindings.GetByID(ctx, session.InitialBindingID)
	if err != nil {
		return readmodel.Upload{}, apperr.Dependency("read initial upload binding", err)
	}
	return readmodel.Upload{File: f, Session: session, Binding: b}, nil
}
