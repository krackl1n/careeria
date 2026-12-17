package conversation

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/directpair"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

type Conversation struct {
	ID           uuid.UUID
	Type         Type
	ContextID    uuid.UUID
	Status       Status
	DirectPair   *directpair.Pair
	Participants []participant.Participant
	NextSequence int64
	Version      int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewDirect(id, first, second uuid.UUID, now time.Time) (*Conversation, error) {
	if id == uuid.Nil || now.IsZero() {
		return nil, fmt.Errorf("%w: conversation identity and time are required", domain.ErrInvalid)
	}

	pair, err := directpair.New(first, second)
	if err != nil {
		return nil, err
	}

	low, err := participant.New(id, pair.Low, participant.Member, 1, now)
	if err != nil {
		return nil, err
	}

	high, err := participant.New(id, pair.High, participant.Member, 1, now)
	if err != nil {
		return nil, err
	}

	return &Conversation{
		ID:           id,
		Type:         Direct,
		Status:       Active,
		DirectPair:   &pair,
		Participants: []participant.Participant{low, high},
		NextSequence: 1,
		Version:      1,
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}, nil
}

func NewContext(
	id, contextID, creatorID uuid.UUID,
	kind Type,
	members []uuid.UUID,
	limits policy.Conversation,
	now time.Time,
) (*Conversation, error) {
	if err := limits.Validate(); err != nil {
		return nil, err
	}

	if id == uuid.Nil || contextID == uuid.Nil || creatorID == uuid.Nil || !kind.Contextual() || now.IsZero() {
		return nil, fmt.Errorf("%w: contextual conversation requires identities, context and type", domain.ErrInvalid)
	}

	if !slices.Contains(members, creatorID) {
		members = append(append([]uuid.UUID(nil), members...), creatorID)
	}
	if len(members) == 0 || len(members) > limits.MaxParticipants {
		return nil, fmt.Errorf("%w: invalid participant count", domain.ErrLimit)
	}

	seen := map[uuid.UUID]bool{}
	items := make([]participant.Participant, 0, len(members))
	for _, member := range members {
		if seen[member] {
			return nil, fmt.Errorf("%w: duplicate participant", domain.ErrInvalid)
		}

		seen[member] = true
		role := participant.Member
		if member == creatorID {
			role = participant.Owner
		}

		p, err := participant.New(id, member, role, 1, now)
		if err != nil {
			return nil, err
		}

		items = append(items, p)
	}

	if !seen[creatorID] {
		return nil, fmt.Errorf("%w: creator must be an initial participant", domain.ErrInvalid)
	}

	return &Conversation{
		ID:           id,
		Type:         kind,
		ContextID:    contextID,
		Status:       Active,
		Participants: items,
		NextSequence: 1,
		Version:      1,
		CreatedAt:    now.UTC(),
		UpdatedAt:    now.UTC(),
	}, nil
}

func (c *Conversation) ExpectVersion(expected int64) error {
	if expected < 1 || c.Version != expected {
		return fmt.Errorf("%w: expected conversation version %d, actual %d", domain.ErrConflict, expected, c.Version)
	}

	return nil
}

func (c *Conversation) Participant(id uuid.UUID) (participant.Participant, error) {
	for _, p := range c.Participants {
		if p.IdentityID == id {
			return p, nil
		}
	}

	return participant.Participant{}, fmt.Errorf("%w: identity is not a conversation participant", domain.ErrForbidden)
}

func (c *Conversation) RequireRead(actorID uuid.UUID) (participant.Participant, error) {
	if c.Status != Active && c.Status != ReadOnly {
		return participant.Participant{}, fmt.Errorf("%w: conversation is not readable", domain.ErrState)
	}

	p, err := c.Participant(actorID)
	if err != nil {
		return participant.Participant{}, err
	}

	if err := p.RequireActive(); err != nil {
		return participant.Participant{}, err
	}

	return p, nil
}

func (c *Conversation) RequireWrite(actorID uuid.UUID) error {
	if _, err := c.RequireRead(actorID); err != nil {
		return err
	}

	if c.Status != Active {
		return fmt.Errorf("%w: conversation is read only", domain.ErrState)
	}

	return nil
}

func (c *Conversation) checkChange(expected int64, now time.Time) error {
	if err := c.ExpectVersion(expected); err != nil {
		return err
	}

	if now.IsZero() || now.Before(c.UpdatedAt) || c.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid conversation change time or version", domain.ErrInvalid)
	}

	return nil
}

func (c *Conversation) GuardInteraction(actorID uuid.UUID, expected int64, now time.Time) error {
	if _, err := c.RequireRead(actorID); err != nil {
		return err
	}

	if err := c.checkChange(expected, now); err != nil {
		return err
	}

	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Conversation) GuardMessageChange(actorID uuid.UUID, expected int64, now time.Time) error {
	if err := c.RequireWrite(actorID); err != nil {
		return err
	}

	if err := c.checkChange(expected, now); err != nil {
		return err
	}

	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Conversation) AllocateSequence(senderID uuid.UUID, expected int64, now time.Time) (int64, error) {
	if err := c.RequireWrite(senderID); err != nil {
		return 0, err
	}

	if c.NextSequence < 1 || c.NextSequence == math.MaxInt64 {
		return 0, fmt.Errorf("%w: message sequence exhausted", domain.ErrLimit)
	}

	if err := c.checkChange(expected, now); err != nil {
		return 0, err
	}

	sequence := c.NextSequence
	c.NextSequence++
	c.Version++
	c.UpdatedAt = now.UTC()
	return sequence, nil
}

func (c *Conversation) AddParticipant(actorID, identityID uuid.UUID, expected int64, limits policy.Conversation, now time.Time) error {
	if c.Type == Direct {
		return domain.ErrDirectComposition
	}

	if err := c.RequireWrite(actorID); err != nil {
		return err
	}

	actor, err := c.Participant(actorID)
	if err != nil {
		return err
	}

	if actor.Role != participant.Owner {
		return fmt.Errorf("%w: composition owner is required", domain.ErrForbidden)
	}

	if err := limits.Validate(); err != nil {
		return err
	}

	for _, p := range c.Participants {
		if p.IdentityID == identityID {
			if p.Status == participant.Removed {
				return domain.ErrParticipantRemoved
			}

			return domain.ErrAlreadyExists
		}
	}

	if len(c.Participants) >= limits.MaxParticipants {
		return fmt.Errorf("%w: conversation participant history limit reached", domain.ErrLimit)
	}

	if err := c.checkChange(expected, now); err != nil {
		return err
	}

	p, err := participant.New(c.ID, identityID, participant.Member, c.NextSequence, now)
	if err != nil {
		return err
	}

	c.Participants = append(c.Participants, p)
	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Conversation) RemoveParticipant(actorID, identityID uuid.UUID, expected int64, now time.Time) error {
	if c.Type == Direct {
		return domain.ErrDirectComposition
	}

	if err := c.RequireWrite(actorID); err != nil {
		return err
	}

	actor, err := c.Participant(actorID)
	if err != nil {
		return err
	}

	if actor.Role != participant.Owner {
		return fmt.Errorf("%w: composition owner is required", domain.ErrForbidden)
	}

	index := -1
	owners := 0
	for i, p := range c.Participants {
		if p.Status == participant.Active && p.Role == participant.Owner {
			owners++
		}

		if p.IdentityID == identityID {
			index = i
		}
	}

	if index < 0 {
		return domain.ErrNotFound
	}

	p := c.Participants[index]
	if p.Status == participant.Removed {
		return domain.ErrParticipantRemoved
	}

	if p.Role == participant.Owner && owners <= 1 {
		return domain.ErrLastOwner
	}

	if err := c.checkChange(expected, now); err != nil {
		return err
	}

	if err := p.Remove(now); err != nil {
		return err
	}

	c.Participants[index] = p
	c.Version++
	c.UpdatedAt = now.UTC()
	return nil
}

func (c *Conversation) ArchiveFor(actorID uuid.UUID, expected int64, now time.Time) (bool, error) {
	if _, err := c.RequireRead(actorID); err != nil {
		return false, err
	}

	if err := c.checkChange(expected, now); err != nil {
		return false, err
	}

	for i := range c.Participants {
		if c.Participants[i].IdentityID == actorID {
			changed, err := c.Participants[i].Archive(now)
			if err != nil {
				return false, err
			}

			if changed {
				c.Version++
				c.UpdatedAt = now.UTC()
			}

			return changed, nil
		}
	}

	return false, domain.ErrForbidden
}

func (c *Conversation) UnarchiveFor(actorID uuid.UUID, expected int64, now time.Time) (bool, error) {
	if _, err := c.RequireRead(actorID); err != nil {
		return false, err
	}

	if err := c.checkChange(expected, now); err != nil {
		return false, err
	}

	for i := range c.Participants {
		if c.Participants[i].IdentityID == actorID {
			changed, err := c.Participants[i].Unarchive()
			if err != nil {
				return false, err
			}

			if changed {
				c.Version++
				c.UpdatedAt = now.UTC()
			}

			return changed, nil
		}
	}

	return false, domain.ErrForbidden
}

func (c *Conversation) CloseToReadOnly(expected int64, now time.Time) (bool, error) {
	if err := c.checkChange(expected, now); err != nil {
		return false, err
	}

	if c.Status == ReadOnly {
		return false, nil
	}

	if c.Status != Active {
		return false, domain.ErrState
	}

	c.Status = ReadOnly
	c.Version++
	c.UpdatedAt = now.UTC()
	return true, nil
}

func (c *Conversation) ParticipantIDs() []uuid.UUID {
	ids := make([]uuid.UUID, len(c.Participants))
	for i, p := range c.Participants {
		ids[i] = p.IdentityID
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	return ids
}
