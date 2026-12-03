package support

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
)

type Clock interface{ Now() time.Time }
type IDs interface{ New() uuid.UUID }
type Core struct {
	Profiles     ports.Profile
	Outbox       ports.Outbox
	Transactions ports.TransactionManager
	Clock        Clock
	IDs          IDs
}

func (c Core) Validate() error {
	if c.Profiles == nil || c.Outbox == nil || c.Transactions == nil || c.Clock == nil || c.IDs == nil {
		return domain.ErrInvalid
	}
	return nil
}
func (c Core) Now() time.Time { return c.Clock.Now().UTC().Truncate(time.Microsecond) }
func (c Core) OwnedProfile(ctx context.Context, actor, id uuid.UUID) (*profile.Profile, error) {
	if actor == uuid.Nil {
		return nil, domain.ErrUnauthenticated
	}
	if id == uuid.Nil {
		return nil, domain.ErrInvalid
	}
	p, err := c.Profiles.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if p.Snapshot().IdentityID != actor {
		return nil, domain.ErrNotFound
	}
	return p, nil
}
func (c Core) Guard(ctx context.Context, t command.Target) (int64, error) {
	p, err := c.OwnedProfile(ctx, t.ActorID, t.CandidateID)
	if err != nil {
		return 0, err
	}
	if p.Snapshot().Lifecycle != profile.Active {
		return 0, domain.ErrState
	}
	return c.Profiles.GuardActive(ctx, t.CandidateID, t.ActorID, t.ExpectedProfileVersion, c.Now())
}
