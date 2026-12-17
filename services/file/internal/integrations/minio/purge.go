package minio

import (
	"context"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func (c *Client) Purge(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("purge file key: %w", domain.ErrInvalid)
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	for item := range c.core.ListIncompleteUploads(ctx, c.cfg.Bucket, key, true) {
		if item.Err != nil {
			return false, storageError("list incomplete uploads for cleanup", item.Err)
		}
		if item.Key != key {
			continue
		}
		if err := c.core.AbortMultipartUpload(ctx, c.cfg.Bucket, key, item.UploadID); err != nil && minio.ToErrorResponse(err).Code != "NoSuchUpload" {
			return false, storageError("abort multipart upload", err)
		}
	}
	for item := range c.core.Client.ListObjects(ctx, c.cfg.Bucket, minio.ListObjectsOptions{Prefix: key, Recursive: true, WithVersions: true}) {
		if item.Err != nil {
			return false, storageError("list file versions", item.Err)
		}
		if item.Key != key {
			continue
		}
		if err := c.core.RemoveObject(ctx, c.cfg.Bucket, key, minio.RemoveObjectOptions{VersionID: item.VersionID}); err != nil {
			return false, storageError("delete file version", err)
		}
	}
	timer := time.NewTimer(c.cfg.SettleDelay)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		return false, ctx.Err()
	}
	for item := range c.core.ListIncompleteUploads(ctx, c.cfg.Bucket, key, true) {
		if item.Err != nil {
			return false, storageError("verify multipart cleanup", item.Err)
		}
		if item.Key == key {
			return false, nil
		}
	}
	for item := range c.core.Client.ListObjects(ctx, c.cfg.Bucket, minio.ListObjectsOptions{Prefix: key, Recursive: true, WithVersions: true}) {
		if item.Err != nil {
			return false, storageError("verify file cleanup", item.Err)
		}
		if item.Key == key {
			return false, nil
		}
	}
	return true, nil
}
