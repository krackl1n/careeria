package conference

import (
	"context"
	"strings"

	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
)

type LiveKitClient interface {
	CreateRoom(context.Context, string) (string, error)
	DeleteRoom(context.Context, string) error
}
type Service struct{ client LiveKitClient }

func NewService(client LiveKitClient) *Service {
	return &Service{client: client}
}

func (s *Service) CreateRoom(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.InvalidArgument("room_name_required", "room name is required", nil)
	}
	if s.client == nil {
		return "", apperr.Unavailable("conference_unavailable", "conference provider is unavailable", nil)
	}
	url, err := s.client.CreateRoom(ctx, name)
	if err != nil || url == "" {
		return "", apperr.Unavailable("conference_unavailable", "conference provider is unavailable", err)
	}
	return url, nil
}

func (s *Service) EndRoom(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return apperr.InvalidArgument("room_name_required", "room name is required", nil)
	}
	if s.client == nil {
		return apperr.Unavailable("conference_unavailable", "conference provider is unavailable", nil)
	}
	if err := s.client.DeleteRoom(ctx, name); err != nil {
		return apperr.Unavailable("conference_unavailable", "conference provider is unavailable", err)
	}
	return nil
}
