package resumeupload

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) Schedule(ctx context.Context, _ uuid.UUID, v resumeversion.Version, override *uuid.UUID, reason string) error {
	if override != nil {
		v.FileID = override
	}
	return s.ScheduleMany(ctx, []resumeversion.Version{v}, reason)
}

func (s *Service) ScheduleMany(ctx context.Context, versions []resumeversion.Version, reason string) error {
	ids := make([]uuid.UUID, len(versions))
	for i, v := range versions {
		ids[i] = v.ID
	}
	existing, err := s.deps.Cleanup.GetByVersions(ctx, ids)
	if err != nil {
		return fmt.Errorf("load cleanup batch: %w", err)
	}
	byVersion := make(map[uuid.UUID]*cleanup.Job, len(existing))
	for _, j := range existing {
		byVersion[j.ResumeVersionID] = j
	}
	created := make([]*cleanup.Job, 0, len(versions))
	updates := make([]*cleanup.Job, 0, len(existing))
	expected := make([]int64, 0, len(existing))
	now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
	for _, v := range versions {
		if j, found := byVersion[v.ID]; found {
			before := j.Version
			if err := j.Schedule(v.FileID, now); err != nil {
				return fmt.Errorf("reschedule cleanup: %w", err)
			}
			updates = append(updates, j)
			expected = append(expected, before)
		} else {
			j, err := cleanup.New(uuid.NewSHA1(v.ID, []byte("cleanup-job")), v.ID, uuid.NewSHA1(v.ID, []byte("cleanup-release")), v.OperationID, v.FileID, reason, now)
			if err != nil {
				return fmt.Errorf("schedule cleanup: %w", err)
			}
			created = append(created, j)
		}
	}
	if err := s.deps.Cleanup.UpdateBatch(ctx, updates, expected); err != nil {
		return fmt.Errorf("reschedule cleanup batch: %w", err)
	}
	return s.deps.Cleanup.CreateBatch(ctx, created)
}
