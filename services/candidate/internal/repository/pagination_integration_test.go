package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func TestListResumes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
		owner bool
		want  int
	}{
		{
			"one per page",
			1,
			true,
			3,
		},
		{
			"two per page",
			2,
			true,
			3,
		},
		{
			"one full page",
			100,
			true,
			3,
		},
		{
			"hidden unfinished resumes",
			2,
			false,
			0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			for i := 0; i < 2; i++ {
				r, err := resume.New(uuid.New(), f.p.ID, "CV", "en", f.now)
				must(t, err)
				must(t, f.repos.Resumes().Create(ctx, r, uuid.New(), "resume"))
			}
			var cursor *view.Cursor
			seen := map[uuid.UUID]bool{}
			for {
				page, err := f.repos.Reader().ListResumes(ctx, f.p.ID, tc.owner, tc.limit, cursor)
				must(t, err)
				if len(page.Resumes) > tc.limit {
					t.Fatal("limit exceeded")
				}
				for _, r := range page.Resumes {
					if seen[r.ID] {
						t.Fatal("cursor repeated a row")
					}
					seen[r.ID] = true
				}
				if page.Next == nil {
					break
				}
				cursor = page.Next
			}
			if len(seen) != tc.want {
				t.Fatal("cursor skipped rows or exposed unfinished resumes")
			}
		})
	}
}

func TestListVersions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
	}{
		{
			"one per page",
			1,
		},
		{
			"two per page",
			2,
		},
		{
			"one full page",
			100,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			for i := int32(2); i <= 3; i++ {
				v, err := resumeversion.New(uuid.New(), f.res.ID, uuid.New(), i, "hash", "cv.pdf", f.now)
				must(t, err)
				must(t, f.repos.ResumeVersions().Create(ctx, v))
			}
			var cursor *int32
			expected := int32(3)
			for {
				page, err := f.repos.Reader().ListVersions(ctx, f.res.ID, tc.limit, cursor)
				must(t, err)
				for _, v := range page.Versions {
					if v.Ordinal != expected {
						t.Fatal("cursor skipped or repeated ordinal")
					}
					expected--
				}
				if page.NextOrdinal == nil {
					break
				}
				cursor = page.NextOrdinal
			}
			if expected != 0 {
				t.Fatal("version tail missing")
			}
		})
	}
}

func TestFindUnfinished(t *testing.T) {
	for _, tc := range []struct {
		name  string
		early bool
		limit int
		want  int
	}{
		{
			"all unfinished",
			false,
			100,
			2,
		},
		{
			"limited",
			false,
			1,
			1,
		},
		{
			"before creation",
			true,
			100,
			0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			for i := int32(2); i <= 3; i++ {
				v, err := resumeversion.New(uuid.New(), f.res.ID, uuid.New(), i, "hash", "cv.pdf", f.now)
				must(t, err)
				must(t, f.repos.ResumeVersions().Create(ctx, v))
				if i == 3 {
					must(t, v.Cancel(f.now))
					must(t, f.repos.ResumeVersions().Update(ctx, v, 1))
				}
			}
			before := f.now
			if tc.early {
				before = before.Add(-time.Second)
			}
			got, err := f.repos.ResumeVersions().FindUnfinished(ctx, before, tc.limit)
			must(t, err)
			if len(got) != tc.want {
				t.Fatal("unfinished selection ignored time, limit or terminal state")
			}
		})
	}
}
