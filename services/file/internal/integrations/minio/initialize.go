package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
)

func (c *Client) Initialize(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	exists, err := c.core.BucketExists(ctx, c.cfg.Bucket)
	if err != nil {
		return storageError("check private bucket", err)
	}
	if !exists {
		if !c.cfg.CreateBucket {
			return fmt.Errorf("private file bucket does not exist")
		}
		if err := c.core.MakeBucket(ctx, c.cfg.Bucket, minio.MakeBucketOptions{Region: c.cfg.Region}); err != nil {
			code := minio.ToErrorResponse(err).Code
			if code != "BucketAlreadyOwnedByYou" && code != "BucketAlreadyExists" {
				return storageError("create private bucket", err)
			}
		}
	}
	versioning, err := c.core.GetBucketVersioning(ctx, c.cfg.Bucket)
	if err != nil {
		return storageError("read bucket versioning", err)
	}
	if versioning.Status != "Enabled" {
		if !c.cfg.CreateBucket {
			return fmt.Errorf("file bucket versioning must be enabled")
		}
		if err := c.core.SetBucketVersioning(ctx, c.cfg.Bucket, minio.BucketVersioningConfiguration{Status: "Enabled"}); err != nil {
			return storageError("enable bucket versioning", err)
		}
	}
	policy, err := c.core.GetBucketPolicy(ctx, c.cfg.Bucket)
	if err != nil && minio.ToErrorResponse(err).Code != "NoSuchBucketPolicy" {
		return storageError("read bucket access policy", err)
	}
	if policy != "" && policy != "{}" {
		return fmt.Errorf("file bucket must have no anonymous access policy")
	}
	return nil
}
