package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
)

func TestCleanupUpdateMany(t *testing.T) {
	d := newDatabase(t)
	for _, name := range []string{"claim, reclaim and stale fencing"} {
		t.Run(name, func(t *testing.T) {
			c := d.storedConversation(t)
			m := d.sendWithAttachments(t, c, c.Participants[0].IdentityID, 2)
			jobs := make([]*attachmentcleanup.Job, 0, 2)
			for _, a := range m.Attachments {
				job, err := attachmentcleanup.New(
					uuid.New(),
					m.ID,
					a.FileID,
					a.BindingID,
					a.BindOperationID,
					a.ReleaseOperationID,
					"MESSAGE_DELETED",
					d.now,
					d.now,
				)
				requireError(t, err, nil)
				jobs = append(jobs, job)
			}

			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.jobs.CreateMany(ctx, jobs)
			}), nil)
			var claimed []*attachmentcleanup.Job
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				var err error
				claimed, err = d.jobs.LockDue(ctx, d.now, 10)
				if err != nil {
					return err
				}

				versions := make([]int64, len(claimed))
				for i, job := range claimed {
					versions[i] = job.Version
					if err := job.Claim(uuid.New(), time.Minute, d.now); err != nil {
						return err
					}
				}

				return d.jobs.UpdateMany(ctx, claimed, versions)
			}), nil)
			if len(claimed) != 2 {
				t.Fatal("batch selection lost jobs")
			}

			stale := *claimed[0]
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				expired, err := d.jobs.LockExpired(ctx, d.now.Add(time.Minute), 10)
				if err != nil {
					return err
				}

				versions := make([]int64, len(expired))
				for i, job := range expired {
					versions[i] = job.Version
					if err := job.RecoverExpired(d.now.Add(time.Minute), 3, d.now.Add(time.Minute)); err != nil {
						return err
					}
				}

				return d.jobs.UpdateMany(ctx, expired, versions)
			}), nil)
			before := stale.Version
			requireError(t, stale.Succeed(stale.LeaseToken, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				return d.jobs.Update(ctx, &stale, before)
			}), domain.ErrConflict)
			got, err := d.jobs.GetByID(t.Context(), stale.ID)
			requireError(t, err, nil)
			if got.State != attachmentcleanup.Retry || got.ReleaseOperationID != stale.ReleaseOperationID || got.Attempts != 1 {
				t.Fatal("recovery lost stable operation")
			}
		})
	}
}
