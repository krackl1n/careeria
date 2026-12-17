package fileupload

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) GetUpload(ctx context.Context, caller access.Caller, id uuid.UUID) (readmodel.Upload, error) {
	if err := caller.RequireTrusted(); err != nil {
		return readmodel.Upload{}, apperr.Domain("check upload caller", err)
	}
	result, err := s.readUpload(ctx, id)
	if err != nil {
		return readmodel.Upload{}, err
	}
	if err := result.RequireCaller(caller); err != nil {
		return readmodel.Upload{}, apperr.Domain("check upload owner", err)
	}
	if err := s.authorizer.Authorize(ctx, caller, result.Resource(), access.ReadUpload); err != nil {
		return readmodel.Upload{}, apperr.Dependency("authorize upload observation", err)
	}
	return result, nil
}
