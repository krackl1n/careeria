package minio

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func (c *Client) EnsureMultipart(ctx context.Context, m storage.Multipart) (string, error) {
	if m.ObjectKey == "" || m.OperationID == uuid.Nil {
		return "", fmt.Errorf("initialize multipart: %w", domain.ErrInvalid)
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	if m.UploadID != "" {
		return m.UploadID, nil
	}
	for item := range c.core.ListIncompleteUploads(ctx, c.cfg.Bucket, m.ObjectKey, true) {
		if item.Err != nil {
			return "", storageError("find multipart upload", item.Err)
		}
		if item.Key == m.ObjectKey {
			return item.UploadID, nil
		}
	}
	id, err := c.core.NewMultipartUpload(
		ctx,
		c.cfg.Bucket,
		m.ObjectKey,
		minio.PutObjectOptions{ContentType: "application/octet-stream", UserMetadata: map[string]string{"file-operation-id": m.OperationID.String()}},
	)
	if err != nil {
		return "", storageError("initialize multipart upload", err)
	}
	return id, nil
}
