package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func TestResumeCursorAndReconciliation(t *testing.T) {
	client := database(t)
	repos, err := app.New(&app.Dependencies{Postgres: client})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	cid := uuid.New()
	p, err := profile.New(cid, uuid.New(), profile.Presentation{DisplayName: "Pagination"}, now)
	must(t, err)
	must(t, repos.Profiles().Create(ctx, p, uuid.New(), "hash"))
	for i := 0; i < 3; i++ {
		r, err := resume.New(uuid.New(), cid, "CV", "en", now)
		must(t, err)
		must(t, repos.Resumes().Create(ctx, r, uuid.New(), "resume"))
	}

	first, err := repos.Reader().ListResumes(ctx, cid, true, 2, nil)
	must(t, err)
	if len(first.Resumes) != 2 || first.Next == nil {
		t.Fatal("first page incomplete")
	}

	second, err := repos.Reader().ListResumes(ctx, cid, true, 2, first.Next)
	must(t, err)
	if len(second.Resumes) != 1 || second.Next != nil {
		t.Fatal("last page incomplete")
	}

	if second.Resumes[0].ID == first.Resumes[0].ID || second.Resumes[0].ID == first.Resumes[1].ID {
		t.Fatal("cursor repeated a row")
	}

	resID := first.Resumes[0].ID
	for i := int32(1); i <= 3; i++ {
		v, err := resumeversion.New(uuid.New(), resID, uuid.New(), i, "hash", "cv.pdf", now)
		must(t, err)
		must(t, repos.ResumeVersions().Create(ctx, v))
	}

	versions, err := repos.Reader().ListVersions(ctx, resID, 2, nil)
	must(t, err)
	if len(versions.Versions) != 2 || versions.NextOrdinal == nil {
		t.Fatal("version cursor absent")
	}

	tail, err := repos.Reader().ListVersions(ctx, resID, 2, versions.NextOrdinal)
	must(t, err)
	if len(tail.Versions) != 1 || tail.Versions[0].Ordinal != 1 {
		t.Fatal("version cursor skipped/repeated rows")
	}

	unfinished, err := repos.ResumeVersions().FindUnfinished(ctx, now, 100)
	must(t, err)
	count := 0
	for _, v := range unfinished {
		if v.ResumeID == resID {
			count++
		}
	}

	if count != 3 {
		t.Fatal("unfinished attempts missing")
	}

	public, err := repos.Reader().ListResumes(ctx, cid, false, 2, nil)
	must(t, err)
	if len(public.Resumes) != 0 {
		t.Fatal("private or unfinished resume leaked")
	}
}
