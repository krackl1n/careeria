package meeting

import (
	"context"
	"time"

	"github.com/google/uuid"
	d "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

type Client struct{ Registry *RoomStrategy }

func (c Client) Provision(
	ctx context.Context,
	format d.MeetingFormat,
	id, app uuid.UUID,
	kind d.InterviewType,
	start, end time.Time,
	location string,
) (string, error) {
	r, err := c.Registry.Provision(
		ctx,
		format,
		ProvisionRequest{
			InterviewID:   id,
			ApplicationID: app,
			InterviewType: kind,
			StartTime:     start,
			EndTime:       end,
			Location:      location,
		},
	)
	if err != nil {
		return "", err
	}
	return r.MeetingURL, nil
}

func (c Client) Access(
	ctx context.Context,
	format d.MeetingFormat,
	id, actor uuid.UUID,
	role d.ParticipantRole,
	url string,
) (d.MeetingAccess, error) {
	r, err := c.Registry.GenerateAccess(ctx, format, AccessRequest{InterviewID: id, UserID: actor, UserRole: role, MeetingURL: url})
	if err != nil {
		return d.MeetingAccess{}, err
	}
	return d.MeetingAccess{JoinURL: r.JoinURL, Token: r.Token, Instructions: r.Instructions}, nil
}

func (c Client) Teardown(ctx context.Context, format d.MeetingFormat, id uuid.UUID, url string) error {
	return c.Registry.Teardown(ctx, format, TeardownRequest{InterviewID: id, MeetingURL: url})
}
