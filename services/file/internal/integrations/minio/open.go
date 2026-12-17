package minio

import (
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func (c *Client) Open(ctx context.Context, o storage.Object) (io.ReadCloser, error) {
	if err := o.RequirePinned(o.Key); err != nil {
		return nil, err
	}
	if o.VersionID == "null" {
		return nil, domain.ErrObjectVersion
	}
	reader, info, _, err := c.core.GetObject(ctx, c.cfg.Bucket, o.Key, minio.GetObjectOptions{VersionID: o.VersionID})
	if err != nil {
		return nil, storageError("read pinned object", err)
	}
	if info.VersionID != o.VersionID {
		_ = reader.Close()
		return nil, fmt.Errorf("read pinned bytes: %w", domain.ErrObjectVersion)
	}
	if info.Size <= 0 || info.Size > c.cfg.MaxInspectBytes {
		_ = reader.Close()
		return nil, fmt.Errorf("object exceeds inspection limit: %w", domain.ErrContentRejected)
	}
	return reader, nil
}
