package file

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
)

type UploadRequest struct {
	OperationID      uuid.UUID
	IdentityID       uuid.UUID
	CandidateID      uuid.UUID
	ResumeVersionID  uuid.UUID
	Purpose          string
	OriginalFilename string
}

type DownloadRequest struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	FileID          uuid.UUID
	Purpose         string
}

type ReleaseRequest struct {
	OperationID       uuid.UUID
	UploadOperationID uuid.UUID
	CandidateID       uuid.UUID
	ResumeVersionID   uuid.UUID
	FileID            *uuid.UUID
	Purpose           string
}

type Provider interface {
	Begin(context.Context, UploadRequest) (resumefile.UploadResult, error)
	Complete(context.Context, uuid.UUID) (resumefile.Observation, error)
	Lookup(context.Context, uuid.UUID) (resumefile.Observation, error)
	Release(context.Context, ReleaseRequest) error
	Download(context.Context, DownloadRequest) (resumefile.Download, error)
}

type Client struct{ provider Provider }

func New(provider Provider) (*Client, error) {
	if provider == nil {
		return nil, fmt.Errorf("%w: file provider is required", domain.ErrInvalid)
	}
	return &Client{provider: provider}, nil
}

func (c *Client) Begin(ctx context.Context, operationID, identityID, candidateID, versionID uuid.UUID, filename string) (resumefile.UploadResult, error) {
	result, err := c.provider.Begin(ctx, UploadRequest{
		OperationID:      operationID,
		IdentityID:       identityID,
		CandidateID:      candidateID,
		ResumeVersionID:  versionID,
		Purpose:          resumefile.Purpose,
		OriginalFilename: filename,
	})
	if err != nil {
		return resumefile.UploadResult{}, fmt.Errorf("%w: begin file upload", domain.ErrDependency)
	}
	return result, nil
}

func (c *Client) Complete(ctx context.Context, id uuid.UUID) (resumefile.Observation, error) {
	o, err := c.provider.Complete(ctx, id)
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("%w: complete file upload", domain.ErrDependency)
	}
	return o, nil
}

func (c *Client) Lookup(ctx context.Context, id uuid.UUID) (resumefile.Observation, error) {
	o, err := c.provider.Lookup(ctx, id)
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("%w: look up file", domain.ErrDependency)
	}
	return o, nil
}

func (c *Client) Release(ctx context.Context, operationID, uploadOperationID, candidateID, versionID, fileID uuid.UUID) error {
	if err := c.provider.Release(ctx, ReleaseRequest{
		OperationID:       operationID,
		UploadOperationID: uploadOperationID,
		CandidateID:       candidateID,
		ResumeVersionID:   versionID,
		FileID:            &fileID,
		Purpose:           resumefile.Purpose,
	}); err != nil {
		return fmt.Errorf("%w: release file", domain.ErrDependency)
	}
	return nil
}

func (c *Client) Download(ctx context.Context, actorID, candidateID, versionID, fileID uuid.UUID) (resumefile.Download, error) {
	result, err := c.provider.Download(ctx, DownloadRequest{
		ActorID:         actorID,
		CandidateID:     candidateID,
		ResumeVersionID: versionID,
		FileID:          fileID,
		Purpose:         resumefile.Purpose,
	})
	if err != nil {
		return resumefile.Download{}, fmt.Errorf("%w: request file URL", domain.ErrDependency)
	}
	return result, nil
}
