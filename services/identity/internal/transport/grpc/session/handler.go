package session

import (
	"context"
	"fmt"

	identityv1 "github.com/krackl1n/careeria/contracts/gen/careeria/identity/v1"
	"github.com/krackl1n/careeria/services/identity/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/identity/internal/transport/grpc/bearer"
)

type Service interface {
	GetIdentitySession(context.Context, string) (readmodel.IdentitySession, error)
	LogoutIdentitySession(context.Context, string) error
}

type Handler struct {
	identityv1.UnimplementedIdentitySessionServiceServer
	service Service
}

func NewHandler(service Service) *Handler { return &Handler{service: service} }

func (h *Handler) GetIdentitySession(ctx context.Context, _ *identityv1.GetIdentitySessionRequest) (*identityv1.GetIdentitySessionResponse, error) {
	token, err := bearer.Token(ctx)
	if err != nil {
		return nil, err
	}
	output, err := h.service.GetIdentitySession(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("get current session: %w", err)
	}
	return toResponse(output)
}

func (h *Handler) LogoutIdentitySession(ctx context.Context, _ *identityv1.LogoutIdentitySessionRequest) (*identityv1.LogoutIdentitySessionResponse, error) {
	token, err := bearer.Token(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.service.LogoutIdentitySession(ctx, token); err != nil {
		return nil, fmt.Errorf("logout current session: %w", err)
	}
	return &identityv1.LogoutIdentitySessionResponse{}, nil
}
