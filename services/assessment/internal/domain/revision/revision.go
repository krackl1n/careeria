package revision

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

type PolicyValidator interface {
	ValidatePolicy(assessmenttype.Type, grading.Policy) error
}

type Revision struct {
	ID            uuid.UUID
	TemplateID    uuid.UUID
	Ordinal       uint32
	Configuration Configuration
	Tasks         []task.Task
	Status        Status
	Version       int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	PublishedAt   time.Time
}

func New(id, templateID uuid.UUID, ordinal uint32, configuration Configuration, now time.Time) (*Revision, error) {
	if id == uuid.Nil || templateID == uuid.Nil || ordinal == 0 || now.IsZero() {
		return nil, fmt.Errorf("%w: revision identifiers, ordinal and creation time are required", domain.ErrInvalid)
	}
	if err := configuration.ValidateDraft(); err != nil {
		return nil, fmt.Errorf("create draft revision: %w", err)
	}
	return &Revision{
		ID:            id,
		TemplateID:    templateID,
		Ordinal:       ordinal,
		Configuration: configuration,
		Status:        Draft,
		Version:       1,
		CreatedAt:     now.UTC(),
		UpdatedAt:     now.UTC(),
	}, nil
}

func (r *Revision) ReplaceDraft(configuration Configuration, tasks []task.Task, now time.Time) error {
	if err := r.checkChange(now); err != nil {
		return err
	}
	if r.Status != Draft {
		return fmt.Errorf("%w: published revision cannot change", domain.ErrImmutable)
	}
	if err := configuration.ValidateDraft(); err != nil {
		return fmt.Errorf("revise configuration: %w", err)
	}
	if err := r.validateTasks(tasks); err != nil {
		return err
	}
	owned := slices.Clone(tasks)
	slices.SortFunc(owned, func(a, b task.Task) int {
		if a.Position() < b.Position() {
			return -1
		}
		if a.Position() > b.Position() {
			return 1
		}
		return 0
	})
	r.Configuration = configuration
	r.Tasks = owned
	r.Version++
	r.UpdatedAt = now.UTC()
	return nil
}

func (r *Revision) Publish(policies PolicyValidator, supportedLanguages []string, now time.Time) error {
	if err := r.RequirePublishable(policies, supportedLanguages, now); err != nil {
		return err
	}

	r.Status = Published
	r.PublishedAt = now.UTC()
	r.Version++
	r.UpdatedAt = now.UTC()
	return nil
}

func (r *Revision) RequirePublishable(policies PolicyValidator, supportedLanguages []string, now time.Time) error {
	if err := r.checkChange(now); err != nil {
		return err
	}
	if r.Status != Draft {
		return fmt.Errorf("%w: only draft revisions can be published", domain.ErrImmutable)
	}
	if err := r.Configuration.RequireReady(); err != nil {
		return fmt.Errorf("publish revision: %w", err)
	}
	if policies == nil {
		return fmt.Errorf("%w: scoring policy registry is required", domain.ErrInvalid)
	}
	if err := policies.ValidatePolicy(r.Configuration.AssessmentType, r.Configuration.ScoringPolicy); err != nil {
		return fmt.Errorf("publish scoring policy: %w", err)
	}
	if len(r.Tasks) == 0 {
		return fmt.Errorf("%w: revision requires at least one task", domain.ErrNotReady)
	}
	if err := r.validateTasks(r.Tasks); err != nil {
		return err
	}
	for _, item := range r.Tasks {
		if err := item.RequireReady(r.Configuration.ScoringPolicy.AutomaticWeight() > 0, supportedLanguages); err != nil {
			return fmt.Errorf("publish task: %w", err)
		}
	}
	return nil
}

func (r *Revision) RequirePublished() error {
	if r == nil || r.Status != Published {
		return fmt.Errorf("%w: published revision is required", domain.ErrNotPublished)
	}
	if r.ID == uuid.Nil || r.TemplateID == uuid.Nil || r.Ordinal == 0 || r.Version < 1 || len(r.Tasks) == 0 {
		return fmt.Errorf("%w: published revision has incomplete identity or tasks", domain.ErrInvalid)
	}
	if err := r.Configuration.RequireReady(); err != nil {
		return fmt.Errorf("published revision configuration: %w", err)
	}
	return nil
}

func (r *Revision) Task(id uuid.UUID) (task.Task, error) {
	for _, item := range r.Tasks {
		if item.ID() == id && id != uuid.Nil {
			return item, nil
		}
	}
	return task.Task{}, fmt.Errorf("%w: task is not part of revision", domain.ErrNotFound)
}

func (r *Revision) ExpectVersion(expected int64) error {
	if r == nil || expected < 1 || r.Version != expected {
		return fmt.Errorf("%w: revision version differs", domain.ErrVersionConflict)
	}
	return nil
}

func (r *Revision) validateTasks(tasks []task.Task) error {
	ids := make(map[uuid.UUID]bool, len(tasks))
	positions := make(map[uint32]bool, len(tasks))
	for _, item := range tasks {
		if item.RevisionID() != r.ID {
			return fmt.Errorf("%w: task belongs to another revision", domain.ErrScope)
		}
		if item.ID() == uuid.Nil || ids[item.ID()] || positions[item.Position()] {
			return fmt.Errorf("%w: task identifiers and positions must be unique", domain.ErrInvalid)
		}
		ids[item.ID()] = true
		positions[item.Position()] = true
	}
	return nil
}

func (r *Revision) checkChange(now time.Time) error {
	if r == nil || r.ID == uuid.Nil || now.IsZero() || now.Before(r.UpdatedAt) || r.Version < 1 || r.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid revision change time or version", domain.ErrInvalid)
	}
	return nil
}

func (r *Revision) RequireTemplate(templateID uuid.UUID) error {
	if r == nil || templateID == uuid.Nil || r.TemplateID != templateID {
		return fmt.Errorf("revision scope: %w", domain.ErrScope)
	}
	return nil
}
