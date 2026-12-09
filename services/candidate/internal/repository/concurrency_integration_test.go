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

func TestSkillSetRepositoryUpdateConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name    string
		writers int
	}{
		{
			"two writers",
			2,
		},
		{
			"four writers",
			4,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := database(t)
			repos, err := app.New(&app.Dependencies{Postgres: client})
			if err != nil {
				t.Fatal(err)
			}

			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Microsecond)
			cid := uuid.New()
			p, err := profile.New(cid, uuid.New(), profile.Presentation{DisplayName: "CAS"}, now)
			must(t, err)
			must(t, repos.Profiles().Create(ctx, p, uuid.New(), "hash"))
			skills, err := skillset.New(cid, now)
			must(t, err)
			must(t, repos.Skills().Create(ctx, skills))
			a, err := repos.Skills().Get(ctx, cid)
			must(t, err)
			b, err := repos.Skills().Get(ctx, cid)
			must(t, err)
			must(t, a.SetSkills([]skillset.Skill{{
				Key:         "a",
				DisplayName: "A",
			}}, now))
			must(t, b.SetSkills([]skillset.Skill{{
				Key:         "b",
				DisplayName: "B",
			}}, now))
			start := make(chan struct{})
			results := make(chan error, tc.writers)
			for i := 0; i < tc.writers; i++ {
				entity := []*skillset.SkillSet{
					a,
					b,
				}[i%2]
				go func(entity *skillset.SkillSet) { <-start; results <- repos.Skills().Update(ctx, entity, 1) }(entity)
			}

			close(start)
			success, conflicts := 0, 0
			for i := 0; i < tc.writers; i++ {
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

			if success != 1 || conflicts != tc.writers-1 {
				t.Fatalf("successes=%d conflicts=%d", success, conflicts)
			}

			saved, err := repos.Skills().Get(ctx, cid)
			must(t, err)
			if saved.Version != 2 || len(saved.Skills) != 1 {
				t.Fatal("concurrent replacement corrupted collection")
			}
		})
	}
}

func TestProfileRepositoryGuardActive(t *testing.T) {
	for _, tc := range []struct {
		name     string
		outside  bool
		foreign  bool
		stale    bool
		archived bool
		want     error
	}{
		{name: "active owner"},
		{
			name:    "without transaction",
			outside: true,
			want:    domain.ErrTransactionRequired,
		},
		{
			name:    "foreign owner",
			foreign: true,
			want:    domain.ErrConflict,
		},
		{
			name:  "stale",
			stale: true,
			want:  domain.ErrConflict,
		},
		{
			name:     "archived",
			archived: true,
			want:     domain.ErrConflict,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			if tc.archived {
				must(t, f.p.Archive(f.now))
				must(t, f.repos.Profiles().Update(ctx, f.p, 1))
			}
			actor := f.p.IdentityID
			if tc.foreign {
				actor = uuid.New()
			}
			version := f.p.Version
			if tc.stale {
				version++
			}
			call := func(ctx context.Context) error {
				_, err := f.repos.Profiles().GuardActive(ctx, f.p.ID, actor, version, f.now)
				return err
			}
			var err error
			if tc.outside {
				err = call(ctx)
			} else {
				err = f.repos.Transactions().Do(ctx, call)
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
		})
	}
}

func TestProfileRepositoryUpdateConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rollback bool
	}{
		{
			"committed guard blocks stale archive",
			false,
		},
		{
			"rolled back guard allows archive",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			locked, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			abort := errors.New("rollback guard")
			go func() {
				result <- f.repos.Transactions().Do(ctx, func(tx context.Context) error {
					if _, err := f.repos.Profiles().GuardActive(tx, f.p.ID, f.p.IdentityID, 1, f.now); err != nil {
						return err
					}
					close(locked)
					select {
					case <-release:
						if tc.rollback {
							return abort
						}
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
			must(t, f.p.Archive(f.now))
			archive := make(chan error, 1)
			go func() { archive <- f.repos.Profiles().Update(ctx, f.p, 1) }()
			close(release)
			guardErr := <-result
			archiveErr := <-archive
			if tc.rollback {
				if !errors.Is(guardErr, abort) {
					t.Fatal(guardErr)
				}
				must(t, archiveErr)
			} else {
				must(t, guardErr)
				if !errors.Is(archiveErr, domain.ErrConflict) {
					t.Fatal("archive bypassed profile CAS")
				}
			}
		})
	}
}
