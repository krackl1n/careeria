package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func TestConcurrentAggregateCAS(t *testing.T) {
	client := database(t)
	repos := app.NewRepositories(client)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	cid := uuid.New()
	p, err := profile.New(cid, uuid.New(), profile.Details{DisplayName: "CAS"}, now)
	must(t, err)
	must(t, repos.Profiles.Create(ctx, p, uuid.New(), "hash"))
	skills, err := skillset.New(cid, now)
	must(t, err)
	must(t, repos.Skills.Create(ctx, skills))
	a, err := repos.Skills.Get(ctx, cid)
	must(t, err)
	b, err := repos.Skills.Get(ctx, cid)
	must(t, err)
	must(t, a.Replace(1, []skillset.Skill{{Key: "a", DisplayName: "A"}}, now))
	must(t, b.Replace(1, []skillset.Skill{{Key: "b", DisplayName: "B"}}, now))
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, entity := range []*skillset.SkillSet{a, b} {
		go func(entity *skillset.SkillSet) { <-start; results <- repos.Skills.Update(ctx, entity, 1) }(entity)
	}
	close(start)
	success, conflicts := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		switch {
		case err == nil:
			success++
		case errors.Is(err, domain.ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatalf("successes=%d conflicts=%d", success, conflicts)
	}
	saved, err := repos.Skills.Get(ctx, cid)
	must(t, err)
	if saved.Snapshot().Version != 2 || len(saved.Snapshot().Skills) != 1 {
		t.Fatal("concurrent replacement corrupted collection")
	}
}

func TestProfileGuardSerializesArchive(t *testing.T) {
	client := database(t)
	repos := app.NewRepositories(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := time.Now().UTC().Truncate(time.Microsecond)
	cid, identityID := uuid.New(), uuid.New()
	p, err := profile.New(cid, identityID, profile.Details{DisplayName: "Guard"}, now)
	must(t, err)
	must(t, repos.Profiles.Create(ctx, p, uuid.New(), "hash"))
	if _, err := repos.Profiles.GuardActive(ctx, cid, identityID, 1, now); !errors.Is(err, domain.ErrTransactionRequired) {
		t.Fatalf("unguarded transaction accepted: %v", err)
	}
	locked, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		result <- repos.Transactions.Do(ctx, func(tx context.Context) error {
			_, err := repos.Profiles.GuardActive(tx, cid, identityID, 1, now.Add(time.Second))
			if err != nil {
				return err
			}
			close(locked)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-locked:
	case err := <-result:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	must(t, p.Archive(1, now.Add(time.Second)))
	archiveResult := make(chan error, 1)
	go func() { archiveResult <- repos.Profiles.Update(ctx, p, 1) }()
	close(release)
	must(t, <-result)
	if err := <-archiveResult; !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("archive bypassed profile CAS: %v", err)
	}
	current, err := repos.Profiles.Get(ctx, cid)
	must(t, err)
	must(t, current.Archive(2, now.Add(2*time.Second)))
	must(t, repos.Profiles.Update(ctx, current, 2))
	err = repos.Transactions.Do(ctx, func(tx context.Context) error {
		_, err := repos.Profiles.GuardActive(tx, cid, identityID, 3, now.Add(3*time.Second))
		return err
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("archived profile accepted guard: %v", err)
	}
}
