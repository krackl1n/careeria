package file

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
)

func (c Client) Download(ctx context.Context, revisionID, fileID uuid.UUID) (string, string, time.Time, error) {
	files, err := c.resolve(ctx, revisionID, []uuid.UUID{fileID})
	if err != nil {
		return "", "", time.Time{}, err
	}

	grant, err := c.Bindings.GetDownloadURL(ctx, &pb.GetDownloadURLRequest{FileId: fileID.String(), BindingId: files[0].BindingId})
	if err != nil {
		return "", "", time.Time{}, rpcclient.Error("get test suite download grant", err)
	}
	u, err := url.Parse(grant.GetUrl())
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || grant.GetExpiresAt().CheckValid() != nil || !grant.GetExpiresAt().AsTime().After(time.Now()) {
		return "", "", time.Time{}, fmt.Errorf("File returned an invalid test suite download grant")
	}
	return grant.Url, files[0].Sha256, grant.ExpiresAt.AsTime(), nil
}
