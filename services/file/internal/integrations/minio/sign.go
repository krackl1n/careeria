package minio

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func (c *Client) SignUploadPart(ctx context.Context, m storage.Multipart, part int32, deadline time.Time) (storage.SignedURL, error) {
	if m.ObjectKey == "" || m.UploadID == "" || part < 1 || part > 10000 {
		return storage.SignedURL{}, fmt.Errorf("sign upload part: %w", domain.ErrInvalid)
	}
	return c.sign(ctx, http.MethodPut, m.ObjectKey, url.Values{"uploadId": {m.UploadID}, "partNumber": {strconv.Itoa(int(part))}}, deadline)
}

func (c *Client) SignDownload(ctx context.Context, o storage.Object, deadline time.Time) (storage.SignedURL, error) {
	if err := o.RequirePinned(o.Key); err != nil {
		return storage.SignedURL{}, err
	}
	if o.VersionID == "null" {
		return storage.SignedURL{}, domain.ErrObjectVersion
	}
	return c.sign(ctx, http.MethodGet, o.Key, url.Values{"versionId": {o.VersionID}}, deadline)
}

func (c *Client) sign(ctx context.Context, method, key string, params url.Values, deadline time.Time) (storage.SignedURL, error) {
	ttl := time.Until(deadline).Truncate(time.Second)
	if ttl < time.Second || ttl > 7*24*time.Hour {
		return storage.SignedURL{}, fmt.Errorf("sign URL TTL: %w", domain.ErrInvalid)
	}
	u, err := c.signer.Presign(ctx, method, c.cfg.Bucket, key, ttl, params)
	if err != nil {
		return storage.SignedURL{}, storageError("sign file URL", err)
	}
	at, err := time.Parse("20060102T150405Z", u.Query().Get("X-Amz-Date"))
	if err != nil {
		return storage.SignedURL{}, fmt.Errorf("signing date: %w", ErrUnavailable)
	}
	return storage.SignedURL{URL: u.String(), ExpiresAt: at.Add(ttl)}, nil
}
