package repository_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

func TestGetInbox(t *testing.T) {
	for _, limit := range []int{1, 2} {
		t.Run(string(rune('0'+limit)), func(t *testing.T) {
			f := newFixture(t)
			for range 3 {
				schedule(t, f)
				j := claim(t, f)
				if err := f.service.Execute(t.Context(), j.ID, j.LeaseToken); err != nil {
					t.Fatal(err)
				}
			}
			outsider := uuid.New()
			_, err := f.service.Schedule(t.Context(), f.actor, uuid.New(), outsider, ruRevision, content.Parameters{"message": "private"}, f.clock.Now())
			if err != nil {
				t.Fatal(err)
			}
			j := claim(t, f)
			if err := f.service.Execute(t.Context(), j.ID, j.LeaseToken); err != nil {
				t.Fatal(err)
			}
			page, err := f.service.GetInbox(t.Context(), f.recipient, limit, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[uuid.UUID]bool{}
			for {
				for _, item := range page.Notifications {
					if seen[item.ID] || item.RecipientID != f.recipient {
						t.Fatal("duplicate or foreign inbox item")
					}
					seen[item.ID] = true
				}
				if page.Next == nil {
					break
				}
				page, err = f.service.GetInbox(t.Context(), f.recipient, limit, page.Next)
				if err != nil {
					t.Fatal(err)
				}
			}
			if len(seen) != 3 {
				t.Fatalf("read %d items", len(seen))
			}
		})
	}
}
