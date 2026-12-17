package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

type testEmail struct {
	lookupErr error
	sendErr   error
	calls     int
	id        uuid.UUID
	recipient uuid.UUID
}

func (s *testEmail) GetEmail(_ context.Context, id uuid.UUID) (recipient.Email, error) {
	if s.lookupErr != nil {
		return recipient.Email{}, s.lookupErr
	}
	return recipient.NewEmail(id, "peer@example.invalid")
}

func (s *testEmail) Send(_ context.Context, id uuid.UUID, to recipient.Email, message content.Message) (string, error) {
	s.calls++
	if s.id != id || s.recipient != to.IdentityID || message.Body == "" {
		return "", domain.ErrInvalid
	}
	if s.sendErr != nil {
		return "", s.sendErr
	}
	return "receipt", nil
}

func TestExecuteEmail(t *testing.T) {
	for _, tc := range []struct {
		name      string
		lookupErr error
		sendErr   error
		status    job.Status
		attempt   string
		calls     int
	}{
		{name: "accepted", status: job.Succeeded, attempt: "SUCCEEDED", calls: 1},
		{name: "missing verified email", lookupErr: domain.ErrEmailUnavailable, status: job.Failed, attempt: "FAILED"},
		{name: "missing identity", lookupErr: domain.ErrNotFound, status: job.Failed, attempt: "FAILED"},
		{name: "temporary directory outage", lookupErr: errors.New("unavailable"), status: job.Retry, attempt: "FAILED"},
		{name: "permanent rejection", sendErr: domain.ErrDeliveryRejected, status: job.Failed, attempt: "FAILED", calls: 1},
		{name: "temporary SMTP outage", sendErr: errors.New("temporary"), status: job.Retry, attempt: "FAILED", calls: 1},
		{name: "lost acknowledgement", sendErr: domain.ErrDeliveryUnknown, status: job.Retry, attempt: "UNKNOWN", calls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			ctx := t.Context()
			sender := &testEmail{lookupErr: tc.lookupErr, sendErr: tc.sendErr, recipient: f.recipient}
			f.directory = sender
			f.email = sender
			f.service = f.build(t, f.jobs, f.inbox, nil)
			revisionID := uuid.MustParse("07267fad-cf79-4736-94bd-93063cc1c303")
			j, err := f.service.Schedule(ctx, f.actor, uuid.New(), f.recipient, revisionID, content.Parameters{"company_id": uuid.NewString()}, f.clock.Now())
			if err != nil {
				t.Fatal(err)
			}
			sender.id = j.ID
			target := claim(t, f)
			if err := f.service.Execute(ctx, j.ID, target.LeaseToken); err != nil {
				t.Fatal(err)
			}
			if sender.calls != tc.calls || count(t, f, "in_app_notifications") != 0 {
				t.Fatal("unexpected channel or provider calls")
			}
			saved, err := f.jobs.GetByID(ctx, j.ID)
			if err != nil || saved.Status != tc.status {
				t.Fatalf("unexpected job %v (%v)", saved, err)
			}
			var status string
			if err := f.client.Executor(ctx).QueryRow(ctx, "SELECT status FROM public.delivery_attempts WHERE job_id=$1", j.ID).Scan(&status); err != nil || status != tc.attempt {
				t.Fatalf("unexpected attempt %q (%v)", status, err)
			}
			if tc.status != job.Retry {
				return
			}
			if early, err := f.service.FetchPending(ctx, 1); err != nil || len(early) > 0 {
				t.Fatal("retry before backoff")
			}
			f.clock.Advance(time.Minute)
			sender.sendErr = nil
			sender.lookupErr = nil
			target = claim(t, f)
			if err := f.service.Execute(ctx, j.ID, target.LeaseToken); err != nil {
				t.Fatal(err)
			}
			saved, err = f.jobs.GetByID(ctx, j.ID)
			if err != nil || saved.Status != job.Succeeded || saved.AttemptCount != 2 || sender.calls != tc.calls+1 {
				t.Fatal("retry did not complete")
			}
		})
	}
}
