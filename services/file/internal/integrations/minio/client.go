package minio

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var ErrUnavailable = errors.New("object storage unavailable")

type Client struct {
	core      *minio.Core
	signer    *minio.Client
	transport *http.Transport
	cfg       Config
}

func New(cfg Config) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	creds := credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")
	core, err := minio.NewCore(
		cfg.Endpoint,
		&minio.Options{Creds: creds, Secure: cfg.Secure, Region: cfg.Region, Transport: transport, BucketLookup: minio.BucketLookupPath},
	)
	if err != nil {
		return nil, fmt.Errorf("create MinIO client: %w", err)
	}
	signer, err := minio.New(
		cfg.PublicEndpoint,
		&minio.Options{Creds: creds, Secure: cfg.PublicSecure, Region: cfg.Region, Transport: transport, BucketLookup: minio.BucketLookupPath},
	)
	if err != nil {
		return nil, fmt.Errorf("create MinIO signing client: %w", err)
	}
	return &Client{core: core, signer: signer, transport: transport, cfg: cfg}, nil
}

func (c *Client) Close() error { c.transport.CloseIdleConnections(); return nil }
func storageError(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", op, err)
	}
	return fmt.Errorf("%s: %w: %s", op, ErrUnavailable, minio.ToErrorResponse(err).Code)
}
