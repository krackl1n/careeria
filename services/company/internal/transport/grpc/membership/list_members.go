package membership

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/company/internal/transport/grpc/principal"
)

func (h *Handler) ListMembers(ctx context.Context, req *pb.ListMembersRequest) (*pb.ListMembersResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("membership.ListMembers principal: %w", err)
	}

	input, err := converter.ToListMembersInput(req)
	if err != nil {
		return nil, fmt.Errorf("membership.ListMembers request: %w", err)
	}

	value, version, err := h.service.ListMembers(ctx, actor, input.CompanyID, input.Statuses, input.Limit, input.Cursor)
	if err != nil {
		return nil, fmt.Errorf("membership.ListMembers: %w", err)
	}

	response, err := converter.FromListMembersOutput(value, version, input.CompanyID, input.Statuses)
	if err != nil {
		return nil, fmt.Errorf("membership.ListMembers response: %w", err)
	}

	if h.Names != nil && len(response.Members) > 0 {
		ids := make([]string, 0, len(response.Members))
		for _, m := range response.Members {
			ids = append(ids, m.IdentityId)
		}
		if names, err := h.Names.DisplayNames(ctx, ids); err == nil {
			for _, m := range response.Members {
				m.DisplayName = names[m.IdentityId]
			}
		}
	}
	return response, nil
}

func (h *Handler) ListMyMemberships(ctx context.Context, _ *pb.ListMyMembershipsRequest) (*pb.ListMyMembershipsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.service.ListMyMemberships(ctx, actor)
	if err != nil {
		return nil, err
	}
	out := &pb.ListMyMembershipsResponse{}
	for _, m := range items {
		v, err := converter.Member(m)
		if err != nil {
			return nil, err
		}
		out.Members = append(out.Members, v)
	}
	return out, nil
}
