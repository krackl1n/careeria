package minio

import (
	"context"
	"fmt"
	"sort"

	"github.com/minio/minio-go/v7"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func (c *Client) CompleteMultipart(ctx context.Context, m storage.Multipart) (storage.Object, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	if m.ObjectKey == "" || m.UploadID == "" {
		return storage.Object{}, fmt.Errorf("complete multipart: %w", domain.ErrInvalid)
	}
	var parts []minio.CompletePart
	marker := 0
	for {
		result, err := c.core.ListObjectParts(ctx, c.cfg.Bucket, m.ObjectKey, m.UploadID, marker, 1000)
		if err != nil {
			if minio.ToErrorResponse(err).Code == "NoSuchUpload" {
				return c.completedObject(ctx, m)
			}
			return storage.Object{}, storageError("list uploaded parts", err)
		}
		for _, p := range result.ObjectParts {
			parts = append(parts, minio.CompletePart{PartNumber: p.PartNumber, ETag: p.ETag})
		}
		if !result.IsTruncated {
			break
		}
		if result.NextPartNumberMarker <= marker {
			return storage.Object{}, fmt.Errorf("list multipart pagination: %w", ErrUnavailable)
		}
		marker = result.NextPartNumberMarker
	}
	if len(parts) == 0 {
		return storage.Object{}, fmt.Errorf("%w: no uploaded parts", domain.ErrState)
	}
	sort.Slice(parts, func(i, j int) bool { return parts[i].PartNumber < parts[j].PartNumber })
	result, err := c.core.CompleteMultipartUpload(ctx, c.cfg.Bucket, m.ObjectKey, m.UploadID, parts, minio.PutObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchUpload" {
			return c.completedObject(ctx, m)
		}
		return storage.Object{}, storageError("complete uploaded parts", err)
	}
	object := storage.Object{Key: m.ObjectKey, VersionID: result.VersionID}
	if object.VersionID == "null" {
		return storage.Object{}, domain.ErrObjectVersion
	}
	if err := object.RequirePinned(m.ObjectKey); err != nil {
		return storage.Object{}, err
	}
	return object, nil
}

func (c *Client) completedObject(ctx context.Context, m storage.Multipart) (storage.Object, error) {
	info, err := c.core.StatObject(ctx, c.cfg.Bucket, m.ObjectKey, minio.StatObjectOptions{})
	if err != nil {
		return storage.Object{}, storageError("recover completed object", err)
	}
	if info.UserMetadata["File-Operation-Id"] != m.OperationID.String() && info.UserMetadata["file-operation-id"] != m.OperationID.String() {
		return storage.Object{}, fmt.Errorf("%w: completed object belongs to another operation", domain.ErrObjectVersion)
	}
	object := storage.Object{Key: m.ObjectKey, VersionID: info.VersionID}
	if info.VersionID == "null" {
		return storage.Object{}, domain.ErrObjectVersion
	}
	if err := object.RequirePinned(m.ObjectKey); err != nil {
		return storage.Object{}, err
	}
	return object, nil
}
