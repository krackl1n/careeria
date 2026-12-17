package meeting

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	interviewdomain "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

var ErrProviderUnavailable = errors.New("conference provider is unavailable")

type ConferenceClient interface {
	IssueToken(context.Context, string, uuid.UUID, interviewdomain.ParticipantRole) (string, error)
	CreateRoom(ctx context.Context, roomName string) (string, error)
	EndRoom(ctx context.Context, roomName string) error
}

type LiveKitStrategy struct {
	client ConferenceClient
}

func NewLiveKitStrategy(client ConferenceClient) *LiveKitStrategy {
	return &LiveKitStrategy{client: client}
}

func (s *LiveKitStrategy) Format() interviewdomain.MeetingFormat {
	return interviewdomain.FormatOnlineLiveKit
}

func (s *LiveKitStrategy) Provision(ctx context.Context, req ProvisionRequest) (*ProvisionResult, error) {
	if s.client == nil {
		return nil, ErrProviderUnavailable
	}
	roomName := fmt.Sprintf("interview-%s", req.InterviewID)
	url, err := s.client.CreateRoom(ctx, roomName)
	if err != nil {
		return nil, fmt.Errorf("provision livekit room: %w", err)
	}
	if url == "" {
		return nil, ErrProviderUnavailable
	}

	return &ProvisionResult{
		MeetingURL: url,
		Metadata: map[string]string{
			"room_name": roomName,
			"provider":  "livekit",
		},
	}, nil
}

func (s *LiveKitStrategy) GenerateAccess(ctx context.Context, req AccessRequest) (*AccessResult, error) {
	if s.client == nil {
		return nil, ErrProviderUnavailable
	}
	roomName := fmt.Sprintf("interview-%s", req.InterviewID)
	token, err := s.client.IssueToken(ctx, roomName, req.UserID, req.UserRole)
	if err != nil {
		return nil, fmt.Errorf("issue meeting access: %w", err)
	}
	if token == "" {
		return nil, ErrProviderUnavailable
	}
	joinURL := req.MeetingURL

	return &AccessResult{
		JoinURL:      joinURL,
		Token:        token,
		Instructions: "Please check your camera and microphone before joining.",
	}, nil
}

func (s *LiveKitStrategy) Teardown(ctx context.Context, req TeardownRequest) error {
	if s.client == nil {
		return ErrProviderUnavailable
	}

	roomName := fmt.Sprintf("interview-%s", req.InterviewID)
	if err := s.client.EndRoom(ctx, roomName); err != nil {
		return fmt.Errorf("teardown livekit room: %w", err)
	}

	return nil
}
