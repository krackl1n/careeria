package meeting

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

type mockConferenceClient struct {
	err   error
	empty bool
	room  string
	actor uuid.UUID
	role  i.ParticipantRole
}

func (m *mockConferenceClient) CreateRoom(_ context.Context, room string) (string, error) {
	m.room = room
	if m.empty {
		return "", m.err
	}
	return "https://meeting.test/" + room, m.err
}

func (m *mockConferenceClient) EndRoom(_ context.Context, room string) error {
	m.room = room
	return m.err
}

func (m *mockConferenceClient) IssueToken(_ context.Context, room string, actor uuid.UUID, role i.ParticipantRole) (string, error) {
	m.room, m.actor, m.role = room, actor, role
	if m.empty {
		return "", m.err
	}
	return "signed-by-test-provider", m.err
}

func TestRoomStrategyProvision(t *testing.T) {
	providerErr := errors.New("provider failed")
	for _, tc := range []struct {
		name        string
		format      i.MeetingFormat
		missing     bool
		empty       bool
		providerErr error
		location    string
		want        string
		wantErr     error
	}{
		{name: "online", format: i.FormatOnlineLiveKit, want: "https://meeting.test/"},
		{name: "onsite", format: i.FormatOnsite, location: "Office 2", want: "Office 2"},
		{name: "default office", format: i.FormatOnsite, want: "Main Office"},
		{name: "unknown", format: "UNKNOWN", wantErr: ErrUnsupportedFormat},
		{
			name:    "missing provider",
			format:  i.FormatOnlineLiveKit,
			missing: true,
			wantErr: ErrProviderUnavailable,
		},
		{
			name:        "provider error",
			format:      i.FormatOnlineLiveKit,
			providerErr: providerErr,
			wantErr:     providerErr,
		},
		{name: "empty URL", format: i.FormatOnlineLiveKit, empty: true, wantErr: ErrProviderUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := uuid.New()
			client := &mockConferenceClient{err: tc.providerErr, empty: tc.empty}
			var provider ConferenceClient = client
			if tc.missing {
				provider = nil
			}
			strategy := NewRoomStrategy(NewLiveKitStrategy(provider), NewOnsiteStrategy("Main Office"))
			got, err := strategy.Provision(context.Background(), tc.format, ProvisionRequest{InterviewID: id, Location: tc.location})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || got != nil {
					t.Fatalf("got=%v, error=%v", got, err)
				}
				return
			}
			want := tc.want
			if tc.format == i.FormatOnlineLiveKit {
				want += "interview-" + id.String()
			}
			if err != nil || got == nil || got.MeetingURL != want {
				t.Fatalf("got=%v, error=%v", got, err)
			}
		})
	}
}

func TestRoomStrategyGenerateAccess(t *testing.T) {
	providerErr := errors.New("provider failed")
	for _, tc := range []struct {
		name        string
		format      i.MeetingFormat
		missing     bool
		empty       bool
		providerErr error
		wantErr     error
	}{
		{name: "online", format: i.FormatOnlineLiveKit},
		{name: "onsite", format: i.FormatOnsite},
		{name: "unknown", format: "UNKNOWN", wantErr: ErrUnsupportedFormat},
		{
			name:    "missing provider",
			format:  i.FormatOnlineLiveKit,
			missing: true,
			wantErr: ErrProviderUnavailable,
		},
		{
			name:        "provider error",
			format:      i.FormatOnlineLiveKit,
			providerErr: providerErr,
			wantErr:     providerErr,
		},
		{name: "empty token", format: i.FormatOnlineLiveKit, empty: true, wantErr: ErrProviderUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockConferenceClient{err: tc.providerErr, empty: tc.empty}
			var provider ConferenceClient = client
			if tc.missing {
				provider = nil
			}
			strategy := NewRoomStrategy(NewLiveKitStrategy(provider), NewOnsiteStrategy("Main Office"))
			id, actor := uuid.New(), uuid.New()
			req := AccessRequest{InterviewID: id, UserID: actor, UserRole: i.RoleObserver, MeetingURL: "https://meeting.test/join"}
			got, err := strategy.GenerateAccess(context.Background(), tc.format, req)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || got != nil {
					t.Fatalf("got=%v, error=%v", got, err)
				}
				return
			}
			if err != nil || got == nil || got.JoinURL != req.MeetingURL {
				t.Fatalf("got=%v, error=%v", got, err)
			}
			if tc.format == i.FormatOnlineLiveKit && (got.Token != "signed-by-test-provider" || client.actor != actor || client.role != req.UserRole || client.room != "interview-"+id.String()) {
				t.Fatal("provider token identity or room changed")
			}
			if tc.format == i.FormatOnsite && (got.Token != "" || got.Instructions == "") {
				t.Fatal("invalid onsite access")
			}
		})
	}
}

func TestRoomStrategyTeardown(t *testing.T) {
	providerErr := errors.New("provider failed")
	for _, tc := range []struct {
		name        string
		format      i.MeetingFormat
		missing     bool
		providerErr error
		wantErr     error
	}{
		{name: "online", format: i.FormatOnlineLiveKit},
		{name: "onsite", format: i.FormatOnsite},
		{name: "unknown", format: "UNKNOWN", wantErr: ErrUnsupportedFormat},
		{
			name:    "missing provider",
			format:  i.FormatOnlineLiveKit,
			missing: true,
			wantErr: ErrProviderUnavailable,
		},
		{
			name:        "provider error",
			format:      i.FormatOnlineLiveKit,
			providerErr: providerErr,
			wantErr:     providerErr,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockConferenceClient{err: tc.providerErr}
			var provider ConferenceClient = client
			if tc.missing {
				provider = nil
			}
			strategy := NewRoomStrategy(NewLiveKitStrategy(provider), NewOnsiteStrategy("Main Office"))
			id := uuid.New()
			err := strategy.Teardown(context.Background(), tc.format, TeardownRequest{InterviewID: id})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error=%v, want=%v", err, tc.wantErr)
			}
			if err == nil && tc.format == i.FormatOnlineLiveKit && client.room != "interview-"+id.String() {
				t.Fatal("wrong room released")
			}
		})
	}
}
