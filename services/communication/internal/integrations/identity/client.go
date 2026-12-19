package identity

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
)

type Directory struct {
	client pb.IdentityDirectoryServiceClient
}

func NewDirectory(client pb.IdentityDirectoryServiceClient) (*Directory, error) {
	if client == nil {
		return nil, fmt.Errorf("identity directory gRPC client is required")
	}
	return &Directory{client: client}, nil
}
func (d *Directory) RequireActive(ctx context.Context, ids []uuid.UUID) error {
	values := make([]string, len(ids))
	for i, id := range ids {
		values[i] = id.String()
	}
	result, err := d.client.RequireActiveIdentities(ctx, &pb.RequireActiveIdentitiesRequest{IdentityIds: values})
	if err != nil {
		return rpcclient.Error("require active identities", err)
	}
	if result == nil {
		return fmt.Errorf("Identity returned no directory result")
	}
	return nil
}

func (d *Directory) DisplayNames(ctx context.Context, ids []string) (map[string]string, error) {
	result, err := d.client.RequireActiveIdentities(ctx, &pb.RequireActiveIdentitiesRequest{IdentityIds: ids, IncludeDisplayNames: true})
	if err != nil {
		return nil, rpcclient.Error("resolve participant names", err)
	}
	return result.GetDisplayNames(), nil
}
