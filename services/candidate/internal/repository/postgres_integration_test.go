package repository_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	event "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/testutil"
)

func database(t *testing.T) *postgres.Client { return testutil.Database(t) }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type repositoryFixture struct {
	client   *postgres.Client
	repos    *app.App
	p        *profile.Profile
	exp      *experience.Experience
	edu      *education.Education
	skills   *skillset.SkillSet
	pref     *preferences.Preferences
	rp       *resumepreference.Preference
	res      *resume.Resume
	v        *resumeversion.Version
	requests map[string]uuid.UUID
	now      time.Time
}

func seedRepositories(t *testing.T) *repositoryFixture {
	t.Helper()
	f := &repositoryFixture{
		client:   database(t),
		requests: map[string]uuid.UUID{},
		now:      time.Now().UTC().Truncate(time.Microsecond),
	}
	var err error
	f.repos, err = app.New(&app.Dependencies{Postgres: f.client})
	must(t, err)
	ctx := context.Background()
	f.p, err = profile.New(uuid.New(), uuid.New(), profile.Presentation{
		DisplayName: "Candidate",
		Links: []profile.Link{{
			Label: "Site",
			URL:   "https://example.com",
		}},
	}, f.now)
	must(t, err)
	for _, kind := range []string{
		"profile",
		"experience",
		"education",
		"resume",
	} {
		f.requests[kind] = uuid.New()
	}
	must(t, f.repos.Profiles().Create(ctx, f.p, f.requests["profile"], "profile-hash"))
	f.skills, err = skillset.New(f.p.ID, f.now)
	must(t, err)
	must(t, f.repos.Skills().Create(ctx, f.skills))
	f.pref, err = preferences.New(f.p.ID, f.now)
	must(t, err)
	must(t, f.repos.Preferences().Create(ctx, f.pref))
	f.rp, err = resumepreference.New(f.p.ID, f.now)
	must(t, err)
	must(t, f.repos.ResumePreferences().Create(ctx, f.rp))
	f.exp, err = experience.New(uuid.New(), f.p.ID, experience.Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC),
	}, f.now)
	must(t, err)
	must(t, f.repos.Experiences().Create(ctx, f.exp, f.requests["experience"], "experience-hash"))
	f.edu, err = education.New(uuid.New(), f.p.ID, education.Studies{Institution: "University"}, f.now)
	must(t, err)
	must(t, f.repos.Educations().Create(ctx, f.edu, f.requests["education"], "education-hash"))
	f.res, err = resume.New(uuid.New(), f.p.ID, "CV", "en", f.now)
	must(t, err)
	must(t, f.repos.Resumes().Create(ctx, f.res, f.requests["resume"], "resume-hash"))
	f.v, err = resumeversion.New(uuid.New(), f.res.ID, uuid.New(), 1, "upload-hash", "cv.pdf", f.now)
	must(t, err)
	must(t, f.repos.ResumeVersions().Create(ctx, f.v))
	return f
}

func TestProfileRepositoryGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			id := f.p.ID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repos.Profiles().Get(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			must(t, err)
			if got.ID != id || got.Version != 1 {
				t.Fatal("identity or revision lost")
			}
		})
	}
}

func TestProfileRepositoryCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		foreign   bool
	}{
		{
			"new",
			false,
			false,
		},
		{
			"duplicate",
			true,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			entity := *f.p
			entity.ID = uuid.New()
			entity.IdentityID = uuid.New()
			request := uuid.New()
			if tc.duplicate {
				request = f.requests["profile"]
			}
			err := f.repos.Profiles().Create(context.Background(), &entity, request, "new-hash")
			var want error
			if tc.duplicate {
				want = domain.ErrAlreadyExists
			}
			if tc.foreign {
				want = domain.ErrInvalid
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err == nil {
				got, err := f.repos.Profiles().Get(context.Background(), entity.ID)
				must(t, err)
				if got.ID != entity.ID {
					t.Fatal("created aggregate missing")
				}
			}
		})
	}
}

func TestProfileRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
		links []profile.Link
	}{
		{
			"clear links",
			false,
			nil,
		},
		{
			"replace links",
			false,
			[]profile.Link{
				{
					Label: "New",
					URL:   "https://new.example",
				},
				{
					Label: "Other",
					URL:   "https://other.example",
				},
			},
		},
		{
			"stale",
			true,
			nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			entity := *f.p
			must(t, entity.RevisePresentation(profile.Presentation{
				DisplayName: "Changed",
				Links:       tc.links,
			}, f.now))
			if tc.stale {
				must(t, f.repos.Profiles().Update(ctx, &entity, 1))
			}
			err := f.repos.Profiles().Update(ctx, &entity, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale update: %v", err)
				}
			} else {
				must(t, err)
			}
			saved, err := f.repos.Profiles().Get(ctx, entity.ID)
			must(t, err)
			if saved.Version != 2 {
				t.Fatal("CAS revision lost")
			}
			if len(saved.Presentation.Links) != len(tc.links) {
				t.Fatal("link replacement lost")
			}
		})
	}
}

func TestExperienceRepositoryGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			id := f.exp.ID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repos.Experiences().Get(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			must(t, err)
			if got.ID != id || got.Version != 1 {
				t.Fatal("identity or revision lost")
			}
			if !got.Employment.StartedOn.Equal(f.exp.Employment.StartedOn) {
				t.Fatal("calendar date changed")
			}
		})
	}
}

func TestExperienceRepositoryCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		foreign   bool
	}{
		{
			"new",
			false,
			false,
		},
		{
			"duplicate",
			true,
			false,
		},
		{
			"foreign parent",
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			entity := *f.exp
			entity.ID = uuid.New()
			request := uuid.New()
			if tc.duplicate {
				request = f.requests["experience"]
			}
			if tc.foreign {
				entity.CandidateID = uuid.New()
			}
			err := f.repos.Experiences().Create(context.Background(), &entity, request, "new-hash")
			var want error
			if tc.duplicate {
				want = domain.ErrAlreadyExists
			}
			if tc.foreign {
				want = domain.ErrInvalid
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err == nil {
				got, err := f.repos.Experiences().Get(context.Background(), entity.ID)
				must(t, err)
				if got.ID != entity.ID {
					t.Fatal("created aggregate missing")
				}
			}
		})
	}
}

func TestExperienceRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"valid",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			entity := *f.exp
			d := entity.Employment
			d.EndedOn = time.Date(2022, 3, 1, 0, 0, 0, 0, time.UTC)
			must(t, entity.CorrectEmployment(d, f.now))
			if tc.stale {
				must(t, f.repos.Experiences().Update(ctx, &entity, 1))
			}
			err := f.repos.Experiences().Update(ctx, &entity, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale update: %v", err)
				}
			} else {
				must(t, err)
			}
			saved, err := f.repos.Experiences().Get(ctx, entity.ID)
			must(t, err)
			if saved.Version != 2 {
				t.Fatal("CAS revision lost")
			}
			if !saved.Employment.EndedOn.Equal(entity.Employment.EndedOn) {
				t.Fatal("end date changed")
			}
		})
	}
}

func TestEducationRepositoryGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			id := f.edu.ID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repos.Educations().Get(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			must(t, err)
			if got.ID != id || got.Version != 1 {
				t.Fatal("identity or revision lost")
			}
			if !got.Studies.StartedOn.IsZero() || !got.Studies.EndedOn.IsZero() {
				t.Fatal("nullable dates became concrete dates")
			}
		})
	}
}

func TestEducationRepositoryCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		foreign   bool
	}{
		{
			"new",
			false,
			false,
		},
		{
			"duplicate",
			true,
			false,
		},
		{
			"foreign parent",
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			entity := *f.edu
			entity.ID = uuid.New()
			request := uuid.New()
			if tc.duplicate {
				request = f.requests["education"]
			}
			if tc.foreign {
				entity.CandidateID = uuid.New()
			}
			err := f.repos.Educations().Create(context.Background(), &entity, request, "new-hash")
			var want error
			if tc.duplicate {
				want = domain.ErrAlreadyExists
			}
			if tc.foreign {
				want = domain.ErrInvalid
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err == nil {
				got, err := f.repos.Educations().Get(context.Background(), entity.ID)
				must(t, err)
				if got.ID != entity.ID {
					t.Fatal("created aggregate missing")
				}
			}
		})
	}
}

func TestEducationRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"valid",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			entity := *f.edu
			must(t, entity.ReviseStudies(education.Studies{Institution: "Other"}, f.now))
			if tc.stale {
				must(t, f.repos.Educations().Update(ctx, &entity, 1))
			}
			err := f.repos.Educations().Update(ctx, &entity, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale update: %v", err)
				}
			} else {
				must(t, err)
			}
			saved, err := f.repos.Educations().Get(ctx, entity.ID)
			must(t, err)
			if saved.Version != 2 {
				t.Fatal("CAS revision lost")
			}
		})
	}
}

func TestResumeRepositoryGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			id := f.res.ID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repos.Resumes().Get(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("error=%v", err)
				}
				return
			}
			must(t, err)
			if got.ID != id || got.Version != 1 {
				t.Fatal("identity or revision lost")
			}
		})
	}
}

func TestResumeRepositoryCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		foreign   bool
	}{
		{
			"new",
			false,
			false,
		},
		{
			"duplicate",
			true,
			false,
		},
		{
			"foreign parent",
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			entity := *f.res
			entity.ID = uuid.New()
			request := uuid.New()
			if tc.duplicate {
				request = f.requests["resume"]
			}
			if tc.foreign {
				entity.CandidateID = uuid.New()
			}
			err := f.repos.Resumes().Create(context.Background(), &entity, request, "new-hash")
			var want error
			if tc.duplicate {
				want = domain.ErrAlreadyExists
			}
			if tc.foreign {
				want = domain.ErrInvalid
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err == nil {
				got, err := f.repos.Resumes().Get(context.Background(), entity.ID)
				must(t, err)
				if got.ID != entity.ID {
					t.Fatal("created aggregate missing")
				}
			}
		})
	}
}

func TestResumeRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"valid",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			entity := *f.res
			must(t, entity.Rename("Other", f.now))
			if tc.stale {
				must(t, f.repos.Resumes().Update(ctx, &entity, 1))
			}
			err := f.repos.Resumes().Update(ctx, &entity, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale update: %v", err)
				}
			} else {
				must(t, err)
			}
			saved, err := f.repos.Resumes().Get(ctx, entity.ID)
			must(t, err)
			if saved.Version != 2 {
				t.Fatal("CAS revision lost")
			}
		})
	}
}

func TestExperienceRepositoryDelete(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"delete",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			version := int64(1)
			if tc.stale {
				version = 2
			}
			err := f.repos.Experiences().Delete(context.Background(), f.exp.ID, f.p.ID, version)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale delete: %v", err)
				}
				return
			}
			must(t, err)
			_, err = f.repos.Experiences().Get(context.Background(), f.exp.ID)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatal("deleted child survived")
			}
		})
	}
}

func TestEducationRepositoryDelete(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"delete",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			version := int64(1)
			if tc.stale {
				version = 2
			}
			err := f.repos.Educations().Delete(context.Background(), f.edu.ID, f.p.ID, version)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatalf("stale delete: %v", err)
				}
				return
			}
			must(t, err)
			_, err = f.repos.Educations().Get(context.Background(), f.edu.ID)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatal("deleted child survived")
			}
		})
	}
}

func TestProfileRepositoryGetByIdentity(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			id := f.p.IdentityID
			if tc.missing {
				id = uuid.New()
			}
			got, err := f.repos.Profiles().GetByIdentity(context.Background(), id)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if got.ID != f.p.ID || len(got.Presentation.Links) != 1 {
				t.Fatal("identity read lost profile or links")
			}
		})
	}
}

func TestCreationRequestRepositoryGet(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kind    string
		missing bool
	}{
		{
			"profile",
			"profile",
			false,
		},
		{
			"experience",
			"experience",
			false,
		},
		{
			"education",
			"education",
			false,
		},
		{
			"resume",
			"resume",
			false,
		},
		{
			"missing",
			"profile",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			key := f.requests[tc.kind]
			if tc.missing {
				key = uuid.New()
			}
			id, hash, err := f.repos.CreationRequests().Get(context.Background(), tc.kind, key)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if id == uuid.Nil || hash != tc.kind+"-hash" {
				t.Fatal("receipt metadata lost")
			}
		})
	}
}

func TestSkillSetRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		count int
		stale bool
	}{
		{
			"clear",
			0,
			false,
		},
		{
			"replace",
			2,
			false,
		},
		{
			"stale",
			1,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			skills := make([]skillset.Skill, tc.count)
			for i := range skills {
				skills[i] = skillset.Skill{
					Key:         fmt.Sprintf("skill-%d", i),
					DisplayName: "Skill",
				}
			}
			must(t, f.skills.SetSkills(skills, f.now))
			ctx := context.Background()
			if tc.stale {
				must(t, f.repos.Skills().Update(ctx, f.skills, 1))
			}
			err := f.repos.Skills().Update(ctx, f.skills, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
			} else {
				must(t, err)
			}
			got, err := f.repos.Skills().Get(ctx, f.p.ID)
			must(t, err)
			if got.Version != 2 || len(got.Skills) != tc.count {
				t.Fatal("skills replacement lost")
			}
		})
	}
}

func TestPreferencesRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		present bool
		stale   bool
	}{
		{
			"present zero",
			true,
			false,
		},
		{
			"absent",
			false,
			false,
		},
		{
			"stale",
			true,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			plan := preferences.CareerPlan{
				DesiredRoles:    []string{"Engineer"},
				SeniorityLevels: []preferences.SeniorityLevel{preferences.SenioritySenior},
				Relocation:      preferences.RelocationNotAllowed,
			}
			if tc.present {
				plan.Compensation = preferences.Compensation{
					Minimum: preferences.Amount{Specified: true},
					Maximum: preferences.Amount{
						MinorUnits: 12345,
						Specified:  true,
					},
					Currency: "USD",
					Period:   preferences.SalaryPerMonth,
				}
			}
			must(t, f.pref.ReviseCareerPlan(plan, f.now))
			ctx := context.Background()
			if tc.stale {
				must(t, f.repos.Preferences().Update(ctx, f.pref, 1))
			}
			err := f.repos.Preferences().Update(ctx, f.pref, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
			} else {
				must(t, err)
			}
			got, err := f.repos.Preferences().Get(ctx, f.p.ID)
			must(t, err)
			if got.CareerPlan.Compensation.Minimum.Specified != tc.present || got.CareerPlan.Relocation != preferences.RelocationNotAllowed || got.CareerPlan.SeniorityLevels[0] != preferences.SenioritySenior {
				t.Fatal("nullability or scalar preference values lost")
			}
			if tc.present && got.CareerPlan.Compensation.Maximum.MinorUnits != 12345 {
				t.Fatal("decimal precision lost")
			}
		})
	}
}

func TestResumeVersionRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		ready bool
		stale bool
	}{
		{
			"bind file",
			false,
			false,
		},
		{
			"ready metadata",
			true,
			false,
		},
		{
			"stale",
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			must(t, f.v.BindFile(uuid.New(), f.now))
			if tc.ready {
				must(t, f.v.StartChecking(f.now))
				must(t, f.v.MarkReady(resumeversion.Metadata{
					MIMEType:  "application/pdf",
					SizeBytes: 123,
					Checksum:  "checksum",
				}, f.now))
			}
			ctx := context.Background()
			if tc.stale {
				must(t, f.repos.ResumeVersions().Update(ctx, f.v, 1))
			}
			err := f.repos.ResumeVersions().Update(ctx, f.v, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
			} else {
				must(t, err)
			}
			got, err := f.repos.ResumeVersions().Get(ctx, f.v.ID)
			must(t, err)
			if got.FileID == nil || *got.FileID != *f.v.FileID {
				t.Fatal("file binding lost")
			}
			if tc.ready && (got.Verified == nil || got.Verified.SizeBytes != 123 || got.Verified.Checksum != "checksum") {
				t.Fatal("verified metadata lost")
			}
		})
	}
}

func TestResumeVersionRepositoryGetByOperation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{
		{
			"existing",
			false,
		},
		{
			"missing",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			operation := f.v.OperationID
			if tc.missing {
				operation = uuid.New()
			}
			got, err := f.repos.ResumeVersions().GetByOperation(context.Background(), operation)
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if got.ID != f.v.ID {
				t.Fatal("operation resolved another version")
			}
		})
	}
}

func TestResumePreferenceRepositoryUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"primary selection",
			false,
		},
		{
			"stale",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			must(t, f.v.BindFile(uuid.New(), f.now))
			must(t, f.v.StartChecking(f.now))
			must(t, f.v.MarkReady(resumeversion.Metadata{
				MIMEType:  "application/pdf",
				SizeBytes: 12,
				Checksum:  "hash",
			}, f.now))
			must(t, f.repos.ResumeVersions().Update(ctx, f.v, 1))
			must(t, f.res.ActivateVersion(f.v, f.now))
			must(t, f.repos.Resumes().Update(ctx, f.res, 1))
			must(t, f.rp.SetPrimary(f.res, f.v, f.now))
			if tc.stale {
				must(t, f.repos.ResumePreferences().Update(ctx, f.rp, 1))
			}
			err := f.repos.ResumePreferences().Update(ctx, f.rp, 1)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
			} else {
				must(t, err)
			}
			got, err := f.repos.ResumePreferences().Get(ctx, f.p.ID)
			must(t, err)
			if got.PrimaryResumeID == nil || *got.PrimaryResumeID != f.res.ID {
				t.Fatal("primary pointer lost")
			}
		})
	}
}

func TestTransactionManagerDo(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rollback bool
	}{
		{
			"commit",
			false,
		},
		{
			"rollback",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := seedRepositories(t)
			ctx := context.Background()
			abort := errors.New("rollback")
			err := f.repos.Transactions().Do(ctx, func(tx context.Context) error {
				if _, err := f.repos.Profiles().GuardActive(tx, f.p.ID, f.p.IdentityID, 1, f.now); err != nil {
					return err
				}
				if err := f.repos.Experiences().Delete(tx, f.exp.ID, f.p.ID, 1); err != nil {
					return err
				}
				if err := f.repos.Outbox().Create(tx, event.Message{
					ID:               uuid.New(),
					EventID:          uuid.New(),
					AggregateID:      f.p.ID,
					AggregateType:    "CandidateProfile",
					AggregateVersion: 2,
					EventType:        "CandidateProfileChanged",
					Payload:          json.RawMessage(`{}`),
					OccurredAt:       f.now,
				}); err != nil {
					return err
				}
				if tc.rollback {
					return abort
				}
				return nil
			})
			if tc.rollback {
				if !errors.Is(err, abort) {
					t.Fatal(err)
				}
			} else {
				must(t, err)
			}
			p, err := f.repos.Profiles().Get(ctx, f.p.ID)
			must(t, err)
			_, childErr := f.repos.Experiences().Get(ctx, f.exp.ID)
			var outbox int
			must(t, f.client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", f.p.ID).Scan(&outbox))
			if tc.rollback {
				if p.Version != 1 || childErr != nil || outbox != 0 {
					t.Fatal("transaction committed only part of write")
				}
			} else if p.Version != 2 || !errors.Is(childErr, domain.ErrNotFound) || outbox != 1 {
				t.Fatal("transaction did not persist all writes")
			}
		})
	}
}
