package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

func TestTransactionRollback(t *testing.T) {
	for _, tc := range []struct {
		name     string
		badEvent bool
	}{{name: "application failure"}, {name: "invalid outbox payload", badEvent: true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			entity, err := template.New(uuid.New(), uuid.New(), "Rollback", d.now)
			requireError(t, err, nil)
			rollback := errors.New("rollback")
			err = d.tx.Do(t.Context(), func(ctx context.Context) error {
				if err := d.templates.Create(ctx, entity, uuid.New(), "hash"); err != nil {
					return err
				}
				payload := []byte(`{"event":"created"}`)
				if tc.badEvent {
					payload = []byte(`[]`)
				}
				if err := d.outbox.Create(ctx, uuid.New(), uuid.New(), entity.ID, "AssessmentTemplate", "AssessmentTemplateCreated", 1, payload, d.now); err != nil {
					return err
				}
				return rollback
			})
			if err == nil {
				t.Fatal("failure committed")
			}
			_, err = d.templates.GetByID(t.Context(), entity.ID)
			requireError(t, err, domain.ErrNotFound)
			var count int
			err = d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.outbox_messages").Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("outbox survived rollback")
			}
		})
	}
}
