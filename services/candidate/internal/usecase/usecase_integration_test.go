package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/cleanupretry"
	eventadapter "github.com/krackl1n/careeria/services/candidate/internal/integrations/events"
	fileclient "github.com/krackl1n/careeria/services/candidate/internal/integrations/file"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/fingerprint"
	"github.com/krackl1n/careeria/services/candidate/internal/service/candidateaccess"
	creationservice "github.com/krackl1n/careeria/services/candidate/internal/service/creation"
	"github.com/krackl1n/careeria/services/candidate/internal/testutil"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/candidatequery"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resumecleanup"
	"github.com/krackl1n/careeria/txmanager"
)

type testServices struct {
	Profile *candidateprofile.Service
	Query   *candidatequery.Service
	Resume  *resume.Service
	Cleanup *resumecleanup.Service
}

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

type accessStub struct {
	deny map[uuid.UUID]bool
	fail bool
}

func (a *accessStub) Check(_ context.Context, _ uuid.UUID, candidateID uuid.UUID, _ uuid.UUID, _ profile.Permission) (bool, error) {
	if a.fail {
		return false, errors.New("authorization offline")
	}

	return !a.deny[candidateID], nil
}

type fileStub struct {
	clock        *fixedClock
	observations map[uuid.UUID]file.Observation
	lostBegin    bool
	completeHook func()
	releases     int
	unknown      bool
}

func noTransaction(ctx context.Context) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok {
		return errors.New("network call inside SQL transaction")
	}

	return nil
}

func (f *fileStub) Begin(ctx context.Context, r fileclient.UploadRequest) (file.UploadResult, error) {
	if err := noTransaction(ctx); err != nil {
		return file.UploadResult{}, err
	}

	o, ok := f.observations[r.OperationID]
	if !ok {
		o = file.Observation{
			Resolved:        true,
			Exists:          true,
			OperationID:     r.OperationID,
			IdentityID:      r.IdentityID,
			CandidateID:     r.CandidateID,
			ResumeVersionID: r.ResumeVersionID,
			FileID:          uuid.New(),
			Purpose:         r.Purpose,
			Status:          resumeversion.Uploading,
		}
		f.observations[r.OperationID] = o
	}

	if f.lostBegin {
		f.lostBegin = false
		return file.UploadResult{}, errors.New("lost response")
	}

	return file.UploadResult{
		Observation: o,
		Upload: &file.UploadInstructions{
			URL:       "https://files.example/upload",
			Method:    "PUT",
			ExpiresAt: f.clock.Now().Add(time.Minute),
		},
	}, nil
}

func (f *fileStub) Complete(ctx context.Context, op uuid.UUID) (file.Observation, error) {
	if err := noTransaction(ctx); err != nil {
		return file.Observation{}, err
	}

	o := f.observations[op]
	o.Status = resumeversion.Ready
	o.BindingVerified = true
	o.Metadata = &resumeversion.Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 123,
		Checksum:  "verified",
	}
	f.observations[op] = o
	if f.completeHook != nil {
		hook := f.completeHook
		f.completeHook = nil
		hook()
	}

	return o, nil
}

func (f *fileStub) Lookup(ctx context.Context, op uuid.UUID) (file.Observation, error) {
	if err := noTransaction(ctx); err != nil {
		return file.Observation{}, err
	}

	if f.unknown {
		return file.Observation{Resolved: false}, nil
	}

	o, ok := f.observations[op]
	if !ok {
		return file.Observation{
			Resolved: true,
			Exists:   false,
		}, nil
	}

	return o, nil
}

func (f *fileStub) Release(ctx context.Context, r fileclient.ReleaseRequest) error {
	if err := noTransaction(ctx); err != nil {
		return err
	}

	delete(f.observations, r.UploadOperationID)
	f.releases++
	return nil
}

func (f *fileStub) Download(ctx context.Context, _ fileclient.DownloadRequest) (file.Download, error) {
	if err := noTransaction(ctx); err != nil {
		return file.Download{}, err
	}

	return file.Download{
		URL:       "https://files.example/download",
		ExpiresAt: f.clock.Now().Add(time.Minute),
	}, nil
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (*testServices, *app.App, *fileStub, *fixedClock, *accessStub) {
	t.Helper()
	client := testutil.Database(t)

	clock := &fixedClock{time.Now().UTC().Truncate(time.Microsecond)}
	files := &fileStub{
		clock:        clock,
		observations: map[uuid.UUID]file.Observation{},
	}
	auth := &accessStub{deny: map[uuid.UUID]bool{}}
	application, err := app.New(&app.Dependencies{
		Postgres: client,
		Config: config.Config{
			CleanupRetry: cleanupretry.Config{
				InitialDelay: time.Second,
				MaxDelay:     1024 * time.Second,
			},
		},
	}, app.WithCleanupOptions(resumecleanup.Options{
		BatchSize: 100,
		Lease:     time.Minute,
	}), app.WithFileProvider(files), app.WithAuthorization(auth), app.WithProviders(clock, idgen.NewUUID()))
	must(t, err)
	profiles, err := application.Profile()
	must(t, err)
	resumes, err := application.Resume()
	must(t, err)
	queries, err := application.Query()
	must(t, err)
	cleanup, err := application.Cleanup()
	services := &testServices{
		Profile: profiles,
		Resume:  resumes,
		Query:   queries,
		Cleanup: cleanup,
	}
	must(t, err)
	return services, application, files, clock, auth
}

type profileTarget struct {
	ActorID                uuid.UUID
	CandidateID            uuid.UUID
	ExpectedProfileVersion int64
}

func create(t *testing.T, s *testServices) profileTarget {
	t.Helper()
	actor := uuid.New()
	p, err := s.Profile.CreateProfile(context.Background(),
		actor,
		uuid.New(),
		profile.Presentation{DisplayName: "Candidate"},
	)
	must(t, err)
	return profileTarget{
		ActorID:                actor,
		CandidateID:            p.ID,
		ExpectedProfileVersion: 1,
	}
}

func current(t *testing.T, r *app.App, target profileTarget) profileTarget {
	t.Helper()
	p, err := r.Profiles().Get(context.Background(), target.CandidateID)
	must(t, err)
	target.ExpectedProfileVersion = p.Version
	return target
}

type failedOutbox struct{ err error }

func (o failedOutbox) Create(context.Context, event.Message) error { return o.err }

func uploadFixture(t *testing.T, s *testServices, repos *app.App, target profileTarget, ready bool) (profileTarget, upload.Upload) {
	t.Helper()
	ctx := context.Background()
	u, err := s.Resume.BeginResumeUpload(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, uuid.New(), "CV", "en", "cv.pdf")
	must(t, err)
	target = current(t, repos, target)
	if ready {
		u, err = s.Resume.CompleteResumeUpload(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, u.Version.ID, u.Version.Version)
		must(t, err)
		target = current(t, repos, target)
	}
	return target, u
}

func failingProfileService(t *testing.T, repositories *app.App, clock *fixedClock, failure error) *candidateprofile.Service {
	t.Helper()
	s, err := candidateprofile.NewService(candidateprofile.Dependencies{
		Access:            candidateaccess.New(repositories.Profiles(), repositories.Resumes(), repositories.ResumeVersions(), clock),
		Events:            eventadapter.NewProfileRecorder(idgen.NewUUID(), clock, failedOutbox{err: failure}),
		Creations:         creationservice.New(repositories.CreationRequests(), repositories.Profiles(), repositories.Experiences(), repositories.Educations()),
		Fingerprints:      fingerprint.Fingerprint{},
		Profiles:          repositories.Profiles(),
		Experiences:       repositories.Experiences(),
		Educations:        repositories.Educations(),
		Skills:            repositories.Skills(),
		Preferences:       repositories.Preferences(),
		ResumePreferences: repositories.ResumePreferences(),
		Transactions:      repositories.Transactions(),
		Clock:             clock,
		IDs:               idgen.NewUUID(),
	})
	must(t, err)
	return s
}

func TestCreateProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		retry    bool
		mismatch bool
	}{
		{name: "new"},
		{
			name:  "retry",
			retry: true,
		},
		{
			name:     "key mismatch",
			retry:    true,
			mismatch: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, _, _, _ := setup(t)
			ctx := context.Background()
			actor, key := uuid.New(), uuid.New()
			details := profile.Presentation{DisplayName: "Candidate"}
			first, err := s.Profile.CreateProfile(ctx, actor, key, details)
			must(t, err)
			result := first
			if tc.retry {
				if tc.mismatch {
					details.DisplayName = "Other"
				}
				result, err = s.Profile.CreateProfile(ctx, actor, key, details)
			}
			if tc.mismatch {
				if !errors.Is(err, domain.ErrIdempotencyConflict) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if result.ID != first.ID {
				t.Fatal("retry duplicated profile")
			}
			own, err := s.Query.GetMyProfile(ctx, actor)
			must(t, err)
			if own.Skills.Version != 1 || own.Preferences.Version != 1 || own.ResumePreference.Version != 1 {
				t.Fatal("default roots were not initialized atomically")
			}
		})
	}
}

func TestAddExperience(t *testing.T) {
	for _, tc := range []struct {
		name     string
		retry    bool
		mismatch bool
		foreign  bool
	}{
		{name: "create"},
		{
			name:  "retry",
			retry: true,
		},
		{
			name:     "key mismatch",
			retry:    true,
			mismatch: true,
		},
		{
			name:    "foreign owner",
			foreign: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			key := uuid.New()
			details := experience.Employment{
				CompanyName: "Company",
				Title:       "Engineer",
				StartedOn:   time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			first, err := s.Profile.AddExperience(ctx, actor, target.CandidateID, target.ExpectedProfileVersion, key, details)
			if tc.foreign {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			result := first
			if tc.retry {
				if tc.mismatch {
					details.Title = "Other"
				}
				result, err = s.Profile.AddExperience(ctx, actor, target.CandidateID, target.ExpectedProfileVersion, key, details)
			}
			if tc.mismatch {
				if !errors.Is(err, domain.ErrIdempotencyConflict) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if result.Experience.ID != first.Experience.ID || result.ProfileVersion != first.ProfileVersion || current(t, repos, target).ExpectedProfileVersion != 2 {
				t.Fatal("retry duplicated child or root guard")
			}
		})
	}
}

func TestAddEducation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		retry    bool
		mismatch bool
		foreign  bool
	}{
		{name: "create"},
		{
			name:  "retry",
			retry: true,
		},
		{
			name:     "key mismatch",
			retry:    true,
			mismatch: true,
		},
		{
			name:    "foreign owner",
			foreign: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			key := uuid.New()
			details := education.Studies{Institution: "University"}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			first, err := s.Profile.AddEducation(ctx, actor, target.CandidateID, target.ExpectedProfileVersion, key, details)
			if tc.foreign {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			result := first
			if tc.retry {
				if tc.mismatch {
					details.Institution = "Other"
				}
				result, err = s.Profile.AddEducation(ctx, actor, target.CandidateID, target.ExpectedProfileVersion, key, details)
			}
			if tc.mismatch {
				if !errors.Is(err, domain.ErrIdempotencyConflict) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if result.Education.ID != first.Education.ID || result.ProfileVersion != first.ProfileVersion || current(t, repos, target).ExpectedProfileVersion != 2 {
				t.Fatal("retry duplicated child or root guard")
			}
		})
	}
}

func TestArchiveProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		stale    bool
		foreign  bool
		archived bool
	}{
		{
			"success",
			false,
			false,
			false,
		},
		{
			"stale",
			true,
			false,
			false,
		},
		{
			"foreign",
			false,
			true,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
				target = current(t, repos, target)
			}
			before := target.ExpectedProfileVersion
			expected := before
			if tc.stale {
				expected++
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			p, err := s.Profile.ArchiveProfile(ctx, actor, target.CandidateID, expected)
			var want error
			if tc.stale {
				want = domain.ErrConflict
			}
			if tc.foreign {
				want = domain.ErrNotFound
			}
			if tc.archived {
				want = domain.ErrState
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if current(t, repos, target).ExpectedProfileVersion != before {
					t.Fatal("rejected command changed root")
				}
				return
			}
			if p.Version != before+1 {
				t.Fatal("command revision lost")
			}
		})
	}
}

func TestReactivateProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		stale    bool
		foreign  bool
		archived bool
	}{
		{
			"success",
			false,
			false,
			false,
		},
		{
			"stale",
			true,
			false,
			false,
		},
		{
			"foreign",
			false,
			true,
			false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
			must(t, err)
			target = current(t, repos, target)
			before := target.ExpectedProfileVersion
			expected := before
			if tc.stale {
				expected++
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			p, err := s.Profile.ReactivateProfile(ctx, actor, target.CandidateID, expected)
			var want error
			if tc.stale {
				want = domain.ErrConflict
			}
			if tc.foreign {
				want = domain.ErrNotFound
			}
			if tc.archived {
				want = domain.ErrState
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if current(t, repos, target).ExpectedProfileVersion != before {
					t.Fatal("rejected command changed root")
				}
				return
			}
			if p.Version != before+1 {
				t.Fatal("command revision lost")
			}
			if p.Visibility != profile.Private || p.SearchStatus != profile.NotLooking {
				t.Fatal("reactivation republished profile")
			}
		})
	}
}

func TestChangeJobSearchStatus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		stale    bool
		foreign  bool
		archived bool
	}{
		{
			"success",
			false,
			false,
			false,
		},
		{
			"stale",
			true,
			false,
			false,
		},
		{
			"foreign",
			false,
			true,
			false,
		},
		{
			"archived",
			false,
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
				target = current(t, repos, target)
			}
			before := target.ExpectedProfileVersion
			expected := before
			if tc.stale {
				expected++
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			p, err := s.Profile.ChangeJobSearchStatus(ctx, actor, target.CandidateID, expected, profile.OpenToWork)
			var want error
			if tc.stale {
				want = domain.ErrConflict
			}
			if tc.foreign {
				want = domain.ErrNotFound
			}
			if tc.archived {
				want = domain.ErrState
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if current(t, repos, target).ExpectedProfileVersion != before {
					t.Fatal("rejected command changed root")
				}
				return
			}
			if p.Version != before+1 {
				t.Fatal("command revision lost")
			}
		})
	}
}

func TestChangeVisibility(t *testing.T) {
	for _, tc := range []struct {
		name     string
		stale    bool
		foreign  bool
		archived bool
	}{
		{
			"success",
			false,
			false,
			false,
		},
		{
			"stale",
			true,
			false,
			false,
		},
		{
			"foreign",
			false,
			true,
			false,
		},
		{
			"archived",
			false,
			false,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
				target = current(t, repos, target)
			}
			before := target.ExpectedProfileVersion
			expected := before
			if tc.stale {
				expected++
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			p, err := s.Profile.ChangeVisibility(ctx, actor, target.CandidateID, expected, profile.Recruiters, profile.Hidden)
			var want error
			if tc.stale {
				want = domain.ErrConflict
			}
			if tc.foreign {
				want = domain.ErrNotFound
			}
			if tc.archived {
				want = domain.ErrState
			}
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if current(t, repos, target).ExpectedProfileVersion != before {
					t.Fatal("rejected command changed root")
				}
				return
			}
			if p.Version != before+1 {
				t.Fatal("command revision lost")
			}
		})
	}
}

func TestUpdateProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		headline string
	}{
		{
			"set",
			"Engineer",
		},
		{
			"clear",
			"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			_, err := s.Profile.ChangeJobSearchStatus(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, profile.OpenToWork)
			must(t, err)
			target = current(t, repos, target)
			p, err := s.Profile.UpdateProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, []profile.PresentationField{profile.HeadlineField}, profile.Presentation{Headline: tc.headline})
			must(t, err)
			if p.SearchStatus != profile.OpenToWork || p.Presentation.DisplayName != "Candidate" || p.Presentation.Headline != tc.headline {
				t.Fatal("partial edit changed independent profile fields")
			}
		})
	}
}

func TestSetSkills(t *testing.T) {
	for _, tc := range []struct {
		name          string
		stale         bool
		foreign       bool
		archived      bool
		outboxFailure bool
		want          error
	}{
		{name: "valid"},
		{
			name:  "stale",
			stale: true,
			want:  domain.ErrConflict,
		},
		{
			name:    "foreign",
			foreign: true,
			want:    domain.ErrNotFound,
		},
		{
			name:     "archived",
			archived: true,
			want:     domain.ErrState,
		},
		{
			name:          "outbox failure",
			outboxFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, clock, _ := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
				target = current(t, repos, target)
			}
			svc := s.Profile
			want := tc.want
			if tc.outboxFailure {
				want = errors.New("outbox unavailable")
				svc = failingProfileService(t, repos, clock, want)
			}
			actor := target.ActorID
			if tc.foreign {
				actor = uuid.New()
			}
			childVersion := int64(1)
			if tc.stale {
				childVersion = 2
			}
			_, err := svc.SetSkills(ctx, actor, target.CandidateID, target.ExpectedProfileVersion, childVersion, []skillset.Skill{{
				Key:         "go",
				DisplayName: "Go",
			}})
			if !errors.Is(err, want) {
				t.Fatalf("error=%v, want %v", err, want)
			}
			if err != nil {
				if current(t, repos, target).ExpectedProfileVersion != target.ExpectedProfileVersion {
					t.Fatal("failed child command committed root guard")
				}
				skills, err := repos.Skills().Get(ctx, target.CandidateID)
				must(t, err)
				if skills.Version != 1 || len(skills.Skills) != 0 {
					t.Fatal("failed child command committed skills")
				}
			}
		})
	}
}

func TestBeginResumeUpload(t *testing.T) {
	for _, tc := range []struct {
		name         string
		lostResponse bool
	}{
		{
			"success",
			false,
		},
		{
			"retry lost response",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, files, _, _ := setup(t)
			target := create(t, s)
			key := uuid.New()
			ctx := context.Background()
			files.lostBegin = tc.lostResponse
			if tc.lostResponse {
				_, err := s.Resume.BeginResumeUpload(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, key, "CV", "en", "cv.pdf")
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatal(err)
				}
			}
			u, err := s.Resume.BeginResumeUpload(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, key, "CV", "en", "cv.pdf")
			must(t, err)
			if len(files.observations) != 1 || u.Version.OperationID != key {
				t.Fatal("begin retry duplicated external upload")
			}
		})
	}
}

func TestCompleteResumeUpload(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		cancelDuringComplete bool
	}{
		{
			"ready",
			false,
		},
		{
			"late response after cancel",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, files, _, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, false)
			ctx := context.Background()
			if tc.cancelDuringComplete {
				files.completeHook = func() {
					_, err := s.Resume.CancelResumeUpload(ctx, target.ActorID, target.CandidateID, u.Version.ID, u.Version.Version)
					must(t, err)
				}
			}
			ready, err := s.Resume.CompleteResumeUpload(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, u.Version.ID, u.Version.Version)
			if tc.cancelDuringComplete {
				if !errors.Is(err, domain.ErrState) {
					t.Fatal(err)
				}
				v, err := repos.ResumeVersions().Get(ctx, u.Version.ID)
				must(t, err)
				if v.Status != resumeversion.Cancelled {
					t.Fatal("late response revived cancelled attempt")
				}
				return
			}
			must(t, err)
			if ready.Version.Status != resumeversion.Ready || ready.Resume.ActiveVersionID == nil {
				t.Fatal("first ready version not activated")
			}
		})
	}
}

func TestBeginResumeVersionUpload(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"next version",
			false,
		},
		{
			"stale resume version",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, true)
			expected := u.Resume.Version
			if tc.stale {
				expected++
			}
			next, err := s.Resume.BeginResumeVersionUpload(context.Background(), target.ActorID, target.CandidateID, target.ExpectedProfileVersion, u.Resume.ID, uuid.New(), expected, "next.pdf")
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if next.Version.Ordinal != u.Version.Ordinal+1 || next.Resume.ActiveVersionID == nil || *next.Resume.ActiveVersionID != u.Version.ID {
				t.Fatal("new upload replaced active document or reused ordinal")
			}
		})
	}
}

func TestSetPrimaryResume(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"select",
			false,
		},
		{
			"stale no-op selection",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, true)
			ctx := context.Background()
			id := u.Resume.ID
			if tc.stale {
				_, err := s.Resume.SetPrimaryResume(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, &id, 1, u.Resume.Version, u.Version.Version)
				must(t, err)
				target = current(t, repos, target)
			}
			selected, err := s.Resume.SetPrimaryResume(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, &id, 1, u.Resume.Version, u.Version.Version)
			if tc.stale {
				if !errors.Is(err, domain.ErrConflict) {
					t.Fatal(err)
				}
				if current(t, repos, target).ExpectedProfileVersion != target.ExpectedProfileVersion {
					t.Fatal("stale selection changed root")
				}
				return
			}
			must(t, err)
			if selected.Preference.PrimaryResumeID == nil || *selected.Preference.PrimaryResumeID != id {
				t.Fatal("selection lost")
			}
		})
	}
}

func TestDeleteResume(t *testing.T) {
	for _, tc := range []struct {
		name    string
		primary bool
	}{
		{
			"normal",
			false,
		},
		{
			"primary",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, true)
			ctx := context.Background()
			preferenceVersion := int64(1)
			if tc.primary {
				selection, err := s.Resume.SetPrimaryResume(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, &u.Resume.ID, 1, u.Resume.Version, u.Version.Version)
				must(t, err)
				preferenceVersion = selection.Preference.Version
				target = current(t, repos, target)
			}
			deleted, err := s.Resume.DeleteResume(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, u.Resume.ID, u.Resume.Version, preferenceVersion)
			must(t, err)
			if deleted.Preference.PrimaryResumeID != nil {
				t.Fatal("deleted primary pointer survived")
			}
			_, err = s.Query.GetResumeDownloadURL(ctx, target.ActorID, u.Version.ID, uuid.Nil)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Fatal("deleted download exposed")
			}
			job, err := repos.CleanupJobs().GetByVersion(ctx, u.Version.ID)
			must(t, err)
			if job.UploadOperationID != u.Version.OperationID {
				t.Fatal("cleanup binding lost")
			}
		})
	}
}

func TestReconcile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		archived bool
	}{
		{
			"active",
			false,
		},
		{
			"archived",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, files, clock, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, false)
			ctx := context.Background()
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
			}
			_, err := files.Complete(ctx, u.Version.OperationID)
			must(t, err)
			must(t, s.Resume.Reconcile(ctx, clock.Now(), 100))
			v, err := repos.ResumeVersions().Get(ctx, u.Version.ID)
			must(t, err)
			r, err := repos.Resumes().Get(ctx, u.Resume.ID)
			must(t, err)
			if v.Status != resumeversion.Ready || (r.ActiveVersionID == nil) != tc.archived {
				t.Fatal("reconciliation ignored profile visibility lifecycle")
			}
		})
	}
}

func TestCleanupRunBatch(t *testing.T) {
	for _, tc := range []struct {
		name    string
		unknown bool
	}{
		{
			"resolved",
			false,
		},
		{
			"retry unresolved lookup",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, files, clock, _ := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, false)
			ctx := context.Background()
			_, err := s.Resume.CancelResumeUpload(ctx, target.ActorID, target.CandidateID, u.Version.ID, u.Version.Version)
			must(t, err)
			files.unknown = tc.unknown
			if tc.unknown {
				if err := s.Cleanup.RunBatch(ctx); !errors.Is(err, domain.ErrDependency) {
					t.Fatalf("unknown lookup acknowledged: %v", err)
				}
				files.unknown = false
				clock.now = clock.now.Add(time.Minute)
			}
			must(t, s.Cleanup.RunBatch(ctx))
			if files.releases == 0 {
				t.Fatal("cleanup retry lost durable job")
			}
		})
	}
}

func TestGetCandidateProfile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		private  bool
		denied   bool
		archived bool
		failure  bool
		want     error
	}{
		{name: "visible"},
		{
			name:    "private",
			private: true,
			want:    domain.ErrNotFound,
		},
		{
			name:   "denied",
			denied: true,
			want:   domain.ErrNotFound,
		},
		{
			name:     "archived",
			archived: true,
			want:     domain.ErrNotFound,
		},
		{
			name:    "authorization offline",
			failure: true,
			want:    domain.ErrDependency,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, auth := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if !tc.private {
				_, err := s.Profile.ChangeVisibility(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, profile.Recruiters, profile.Hidden)
				must(t, err)
				target = current(t, repos, target)
			}
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
			}
			auth.deny[target.CandidateID] = tc.denied
			auth.fail = tc.failure
			doc, err := s.Query.GetCandidateProfile(ctx, uuid.New(), target.CandidateID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want %v", err, tc.want)
			}
			if err == nil && doc.Card.CandidateID != target.CandidateID {
				t.Fatal("wrong projection")
			}
		})
	}
}

func TestListDiscoverableCandidates(t *testing.T) {
	for _, tc := range []struct {
		name     string
		private  bool
		denied   bool
		archived bool
		failure  bool
		want     error
	}{
		{name: "visible"},
		{
			name:    "private",
			private: true,
			want:    domain.ErrNotFound,
		},
		{
			name:   "denied",
			denied: true,
			want:   domain.ErrNotFound,
		},
		{
			name:     "archived",
			archived: true,
			want:     domain.ErrNotFound,
		},
		{
			name:    "authorization offline",
			failure: true,
			want:    domain.ErrDependency,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, auth := setup(t)
			target := create(t, s)
			ctx := context.Background()
			if !tc.private {
				_, err := s.Profile.ChangeVisibility(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, profile.Recruiters, profile.Hidden)
				must(t, err)
				target = current(t, repos, target)
			}
			if tc.archived {
				_, err := s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
				must(t, err)
			}
			auth.deny[target.CandidateID] = tc.denied
			auth.fail = tc.failure
			page, err := s.Query.ListDiscoverableCandidates(ctx, uuid.New(), 1, nil)
			if tc.failure {
				if !errors.Is(err, domain.ErrDependency) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			count := 1
			if tc.private || tc.denied || tc.archived {
				count = 0
			}
			if len(page.Candidates) != count {
				t.Fatal("hidden candidate appeared in discovery")
			}
			if count == 1 && page.Candidates[0].CreatedAt.IsZero() {
				t.Fatal("discovery lacks cursor timestamp")
			}
		})
	}
}

func TestGetResumeDownloadURL(t *testing.T) {
	for _, tc := range []struct {
		name    string
		deleted bool
	}{
		{
			"active ready",
			false,
		},
		{
			"deleted",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, repos, _, _, auth := setup(t)
			target := create(t, s)
			target, u := uploadFixture(t, s, repos, target, true)
			ctx := context.Background()
			if tc.deleted {
				_, err := s.Resume.DeleteResume(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion, u.Resume.ID, u.Resume.Version, 1)
				must(t, err)
			}
			auth.fail = true
			download, err := s.Query.GetResumeDownloadURL(ctx, target.ActorID, u.Version.ID, uuid.Nil)
			if tc.deleted {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatal(err)
				}
				return
			}
			must(t, err)
			if download.URL == "" {
				t.Fatal("owner download depended on recruiter authorization")
			}
		})
	}
}
