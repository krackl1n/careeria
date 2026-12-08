package file

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/clock"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type UploadRequest struct {
	OperationID      uuid.UUID
	IdentityID       uuid.UUID
	CandidateID      uuid.UUID
	ResumeVersionID  uuid.UUID
	Purpose          string
	OriginalFilename string
	MaxBytes         int64
	AllowedMIMETypes []string
}

type DownloadRequest struct {
	ActorID         uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	FileID          uuid.UUID
	Purpose         string
	TTL             time.Duration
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

type Client struct {
	provider Provider
	config   Config
	clock    clock.Clock
}

func New(provider Provider, config Config, clock clock.Clock) (*Client, error) {
	if provider == nil || clock == nil {
		return nil, fmt.Errorf("%w: file provider and clock are required", domain.ErrInvalid)
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	config.ResumeMediaTypes = append([]string(nil), config.ResumeMediaTypes...)
	return &Client{
		provider: provider,
		config:   config,
		clock:    clock,
	}, nil
}

func (c *Client) Begin(ctx context.Context, operationID, identityID, candidateID, versionID uuid.UUID, filename string) (resumefile.UploadResult, error) {
	result, err := c.provider.Begin(ctx, UploadRequest{
		OperationID:      operationID,
		IdentityID:       identityID,
		CandidateID:      candidateID,
		ResumeVersionID:  versionID,
		Purpose:          resumefile.Purpose,
		OriginalFilename: filename,
		MaxBytes:         c.config.ResumeMaxBytes,
		AllowedMIMETypes: append([]string(nil), c.config.ResumeMediaTypes...),
	})
	if err != nil {
		return resumefile.UploadResult{}, fmt.Errorf("%w: begin file upload", domain.ErrDependency)
	}
	if result.Upload != nil {
		if err := validateUpload(*result.Upload, c.clock.Now()); err != nil {
			return resumefile.UploadResult{}, err
		}
	}
	result.Observation, err = c.observation(result.Observation)
	return result, err
}

func (c *Client) Complete(ctx context.Context, id uuid.UUID) (resumefile.Observation, error) {
	o, err := c.provider.Complete(ctx, id)
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("%w: complete file upload", domain.ErrDependency)
	}
	return c.observation(o)
}

func (c *Client) Lookup(ctx context.Context, id uuid.UUID) (resumefile.Observation, error) {
	o, err := c.provider.Lookup(ctx, id)
	if err != nil {
		return resumefile.Observation{}, fmt.Errorf("%w: look up file", domain.ErrDependency)
	}
	return c.observation(o)
}

func (c *Client) observation(o resumefile.Observation) (resumefile.Observation, error) {
	if o.Status == resumeversion.Ready {
		if !o.BindingVerified || o.Metadata == nil || o.Metadata.Validate() != nil {
			return resumefile.Observation{}, fmt.Errorf("%w: unverified file metadata", domain.ErrDependency)
		}
		if !c.config.allowsFile(o.Metadata.MIMEType, o.Metadata.SizeBytes) {
			o.Status = resumeversion.Rejected
			o.Metadata = nil
		}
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
		TTL:             c.config.DownloadTTL,
	})
	if err != nil {
		return resumefile.Download{}, fmt.Errorf("%w: request file URL", domain.ErrDependency)
	}
	now := c.clock.Now()
	if err := validateURL(result.URL, result.ExpiresAt, now); err != nil {
		return resumefile.Download{}, err
	}
	if result.ExpiresAt.After(now.Add(c.config.DownloadTTL)) {
		return resumefile.Download{}, fmt.Errorf("%w: file URL exceeds allowed lifetime", domain.ErrDependency)
	}
	return result, nil
}
