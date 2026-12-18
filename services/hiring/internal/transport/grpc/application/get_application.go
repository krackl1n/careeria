package application

import (
	"context"
	"fmt"
	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetApplication(ctx context.Context, req *pb.GetApplicationRequest) (*pb.GetApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication principal: %w", err)
	}
	input, err := converter.ToGetApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication request: %w", err)
	}
	result, err := h.service.GetApplication(ctx, input.ApplicationID, actor)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication: %w", err)
	}
	return converter.ToGetApplicationResponse(result)
}

func (h *Handler) ListApplications(ctx context.Context, req *pb.ListApplicationsRequest) (*pb.ListApplicationsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	var candidate, vacancy, after uuid.UUID
	for name, field := range map[string]struct {
		value string
		dest  *uuid.UUID
	}{"candidate_id": {req.GetCandidateId(), &candidate}, "vacancy_id": {req.GetVacancyId(), &vacancy}, "page_token": {req.GetPageToken(), &after}} {
		if field.value != "" {
			*field.dest, err = converter.UUID(field.value, name)
			if err != nil {
				return nil, err
			}
		}
	}
	items, next, err := h.service.ListApplications(ctx, actor, candidate, vacancy, after)
	if err != nil {
		return nil, err
	}
	out := &pb.ListApplicationsResponse{}
	for _, v := range items {
		app, err := converter.Application(v)
		if err != nil {
			return nil, err
		}
		out.Applications = append(out.Applications, app)
	}
	if next != uuid.Nil {
		out.NextPageToken = next.String()
	}
	return out, nil
}
