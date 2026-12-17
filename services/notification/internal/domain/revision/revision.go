package revision

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/channel"
)

type Status string

const (
	Draft     Status = "DRAFT"
	Published Status = "PUBLISHED"
)

type Revision struct {
	ID              uuid.UUID
	TemplateID      uuid.UUID
	Number          int
	Channel         channel.Channel
	Locale          string
	SubjectTemplate string
	BodyTemplate    string
	Status          Status
	Version         int64
	CreatedAt       time.Time
}

func New(id, templateID uuid.UUID, number int, deliveryChannel channel.Channel, locale, subject, body string, now time.Time) (*Revision, error) {
	if id == uuid.Nil || templateID == uuid.Nil || number < 1 || !deliveryChannel.Valid() || strings.TrimSpace(locale) == "" || strings.TrimSpace(body) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: invalid template revision", domain.ErrInvalid)
	}
	return &Revision{
		ID:              id,
		TemplateID:      templateID,
		Number:          number,
		Channel:         deliveryChannel,
		Locale:          locale,
		SubjectTemplate: subject,
		BodyTemplate:    body,
		Status:          Draft,
		Version:         1,
		CreatedAt:       now.UTC(),
	}, nil
}

func (r *Revision) Publish() error {
	if r == nil || r.Status != Draft {
		return fmt.Errorf("%w: only draft revisions can be published", domain.ErrState)
	}
	if r.Version == math.MaxInt64 {
		return fmt.Errorf("%w: revision version overflow", domain.ErrInvalid)
	}
	r.Status = Published
	r.Version++
	return nil
}

func (r *Revision) RequirePublished() error {
	if r == nil || r.Status != Published {
		return fmt.Errorf("%w: template revision is not published", domain.ErrState)
	}
	return nil
}

func (r *Revision) RequireChannel(emailEnabled bool) error {
	if !r.Channel.Valid() || r.Channel == channel.Email && !emailEnabled {
		return domain.ErrUnsupportedChannel
	}
	return nil
}
