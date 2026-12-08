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
	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/cleanupretry"
	eventadapter "github.com/krackl1n/careeria/services/candidate/internal/integrations/events"
	fileclient "github.com/krackl1n/careeria/services/candidate/internal/integrations/file"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/fingerprint"
	"github.com/krackl1n/careeria/services/candidate/internal/service/candidateaccess"
	creationservice "github.com/krackl1n/careeria/services/candidate/internal/service/creation"
	"github.com/krackl1n/careeria/services/candidate/internal/testutil"
	inputdto "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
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
			Files: fileclient.Config{
				ResumeMaxBytes:   10485760,
				ResumeMediaTypes: []string{"application/pdf"},
				DownloadTTL:      5 * time.Minute,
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

func create(t *testing.T, s *testServices) inputdto.ProfileTarget {
	t.Helper()
	actor := uuid.New()
	p, err := s.Profile.CreateProfile(context.Background(),
		actor,
		uuid.New(),
		profile.Presentation{DisplayName: "Candidate"},
	)
	must(t, err)
	return inputdto.ProfileTarget{
		ActorID:                actor,
		CandidateID:            p.ID,
		ExpectedProfileVersion: 1,
	}
}

func current(t *testing.T, r *app.App, target inputdto.ProfileTarget) inputdto.ProfileTarget {
	t.Helper()
	p, err := r.Profiles().Get(context.Background(), target.CandidateID)
	must(t, err)
	target.ExpectedProfileVersion = p.Version
	return target
}

func TestProfileUseCases(t *testing.T) {
	s, repos, _, _, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	own, err := s.Query.GetMyProfile(ctx, target.ActorID)
	must(t, err)
	if own.Skills.Version != 1 || own.Preferences.Version != 1 || own.ResumePreference.Version != 1 {
		t.Fatal("default roots not initialized atomically")
	}

	foreign := target
	foreign.ActorID = uuid.New()
	_, err = s.Profile.SetSkills(ctx,
		foreign.ActorID, foreign.CandidateID, foreign.ExpectedProfileVersion,
		1, nil,
	)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ownership bypass: %v", err)
	}

	request := inputdto.ProfileAddExperience{
		ProfileTarget: target,
		RequestID:     uuid.New(),
		Details: experience.Employment{
			CompanyName: "Company",
			Title:       "Engineer",
			StartedOn:   time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
	}
	added, err := s.Profile.AddExperience(ctx, request.ActorID, request.CandidateID, request.ExpectedProfileVersion, request.RequestID, request.Details)
	must(t, err)
	again, err := s.Profile.AddExperience(ctx, request.ActorID, request.CandidateID, request.ExpectedProfileVersion, request.RequestID, request.Details)
	must(t, err)
	if again.Experience.ID != added.Experience.ID || again.ProfileVersion != added.ProfileVersion {
		t.Fatal("retry duplicated child or guard")
	}

	request.Details.Title = "Other"
	_, err = s.Profile.AddExperience(ctx, request.ActorID, request.CandidateID, request.ExpectedProfileVersion, request.RequestID, request.Details)
	if !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("key mismatch: %v", err)
	}

	target = current(t, repos, target)
	_, err = s.Profile.SetSkills(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		2,
		[]skillset.Skill{{
			Key:         "go",
			DisplayName: "Go",
		}},
	)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected child conflict: %v", err)
	}

	if current(t, repos, target).ExpectedProfileVersion != target.ExpectedProfileVersion {
		t.Fatal("failed child CAS advanced profile")
	}

	p, err := s.Profile.ChangeJobSearchStatus(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		profile.OpenToWork,
	)
	must(t, err)
	target.ExpectedProfileVersion = p.Version
	p, err = s.Profile.UpdateProfile(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		[]profile.PresentationField{profile.HeadlineField},
		profile.Presentation{Headline: "Engineer"},
	)
	must(t, err)
	if p.SearchStatus != profile.OpenToWork {
		t.Fatal("editing changed search status")
	}

	target.ExpectedProfileVersion = p.Version
	p, err = s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
	must(t, err)
	target.ExpectedProfileVersion = p.Version
	_, err = s.Profile.SetSkills(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		1, nil,
	)
	if !errors.Is(err, domain.ErrState) {
		t.Fatal("archived mutation accepted")
	}

	p, err = s.Profile.ReactivateProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
	must(t, err)
	if p.Visibility != profile.Private || p.SearchStatus != profile.NotLooking {
		t.Fatal("restore republished profile")
	}
}

func TestResumeUseCases(t *testing.T) {
	s, repos, files, _, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	operation := uuid.New()
	begin := inputdto.ResumeBeginResumeUpload{
		ResumeTarget:     inputdto.ResumeTarget(target),
		OperationID:      operation,
		Title:            "CV",
		Language:         "en",
		OriginalFilename: "cv.pdf",
	}
	files.lostBegin = true
	_, err := s.Resume.BeginResumeUpload(ctx, begin.ActorID, begin.CandidateID, begin.ExpectedProfileVersion, begin.OperationID, begin.Title, begin.Language, begin.OriginalFilename)
	if !errors.Is(err, domain.ErrDependency) {
		t.Fatalf("lost Begin: %v", err)
	}

	upload, err := s.Resume.BeginResumeUpload(ctx, begin.ActorID, begin.CandidateID, begin.ExpectedProfileVersion, begin.OperationID, begin.Title, begin.Language, begin.OriginalFilename)
	must(t, err)
	if len(files.observations) != 1 {
		t.Fatal("Begin retry duplicated external operation")
	}

	target = current(t, repos, target)
	ready, err := s.Resume.CompleteResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		upload.Version.ID,
		upload.Version.Version,
	)
	must(t, err)
	if ready.Version.Status != resumeversion.Ready || ready.Resume.ActiveVersionID == nil {
		t.Fatal("first ready not activated")
	}

	download, err := s.Query.GetResumeDownloadURL(ctx, target.ActorID, ready.Version.ID)
	must(t, err)
	if download.URL == "" {
		t.Fatal("missing download")
	}

	target = current(t, repos, target)
	next, err := s.Resume.BeginResumeVersionUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		ready.Resume.ID,

		uuid.New(), ready.Resume.Version,

		"new.pdf",
	)
	must(t, err)
	target = current(t, repos, target)
	next, err = s.Resume.CompleteResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		next.Version.ID,
		next.Version.Version,
	)
	must(t, err)
	if *next.Resume.ActiveVersionID != ready.Version.ID {
		t.Fatal("new upload replaced active version")
	}

	target = current(t, repos, target)
	id := ready.Resume.ID
	primary, err := s.Resume.SetPrimaryResume(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		&id,
		1,
		next.Resume.Version,
		ready.Version.Version,
	)
	must(t, err)
	target = current(t, repos, target)
	_, err = s.Resume.SetPrimaryResume(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		&id,
		1,
		next.Resume.Version,
		ready.Version.Version,
	)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale no-op primary selection: %v", err)
	}

	if current(t, repos, target).ExpectedProfileVersion != target.ExpectedProfileVersion {
		t.Fatal("stale primary selection changed profile version")
	}

	deleted, err := s.Resume.DeleteResume(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		id,
		next.Resume.Version,
		primary.Preference.Version,
	)
	must(t, err)
	if deleted.Preference.PrimaryResumeID != nil {
		t.Fatal("deleted primary pointer survived")
	}

	_, err = s.Query.GetResumeDownloadURL(ctx, target.ActorID, ready.Version.ID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("deleted download exposed")
	}

	must(t, s.Cleanup.RunBatch(ctx))
	if files.releases < 2 {
		t.Fatal("document bindings not cleaned")
	}
}

func TestLateCompleteAfterCancel(t *testing.T) {
	s, repos, files, _, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	upload, err := s.Resume.BeginResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		uuid.New(),
		"CV", "",

		"cv.pdf",
	)
	must(t, err)
	target = current(t, repos, target)
	vid := upload.Version.ID
	files.completeHook = func() {
		_, err := s.Resume.CancelResumeUpload(ctx,
			target.ActorID,
			target.CandidateID,
			vid,
			upload.Version.Version,
		)
		must(t, err)
	}
	_, err = s.Resume.CompleteResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		vid,
		upload.Version.Version,
	)
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("late complete: %v", err)
	}

	v, err := repos.ResumeVersions().Get(ctx, vid)
	must(t, err)
	if v.Status != resumeversion.Cancelled {
		t.Fatal("late response revived attempt")
	}

	must(t, s.Cleanup.RunBatch(ctx))
}

func TestArchivedReconciliationAndUnknownCleanup(t *testing.T) {
	s, repos, files, clock, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	upload, err := s.Resume.BeginResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		uuid.New(),
		"CV", "",

		"cv.pdf",
	)
	must(t, err)
	target = current(t, repos, target)
	_, err = s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
	must(t, err)
	_, err = files.Complete(ctx, upload.Version.OperationID)
	must(t, err)
	must(t, s.Resume.Reconcile(ctx, clock.Now(), 100))
	v, err := repos.ResumeVersions().Get(ctx, upload.Version.ID)
	must(t, err)
	if v.Status != resumeversion.Ready {
		t.Fatal("archived reconciliation stalled")
	}

	r, err := repos.Resumes().Get(ctx, upload.Resume.ID)
	must(t, err)
	if r.ActiveVersionID != nil {
		t.Fatal("archived reconciliation activated resume")
	}

	target = create(t, s)
	upload, err = s.Resume.BeginResumeUpload(ctx, inputdto.ResumeTarget(target).ActorID, inputdto.ResumeTarget(target).CandidateID, inputdto.ResumeTarget(target).ExpectedProfileVersion,
		uuid.New(),
		"CV", "",

		"cv.pdf",
	)
	must(t, err)
	_, err = s.Resume.CancelResumeUpload(ctx,
		target.ActorID,
		target.CandidateID,
		upload.Version.ID,
		upload.Version.Version,
	)
	must(t, err)
	files.unknown = true
	if err := s.Cleanup.RunBatch(ctx); !errors.Is(err, domain.ErrDependency) {
		t.Fatalf("unknown lookup acknowledged: %v", err)
	}

	files.unknown = false
	clock.now = clock.now.Add(time.Minute)
	must(t, s.Cleanup.RunBatch(ctx))
	if files.releases == 0 {
		t.Fatal("cleanup retry lost job")
	}
}

func TestRecruiterPrivacyAndFailClosed(t *testing.T) {
	s, repos, _, _, auth := setup(t)
	ctx := context.Background()
	target := create(t, s)
	recruiter := uuid.New()
	_, err := s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("private profile exposed: %v", err)
	}

	_, err = s.Profile.ChangeVisibility(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		profile.Recruiters,
		profile.Hidden,
	)
	must(t, err)
	auth.deny[target.CandidateID] = true
	_, err = s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("denied profile exposed: %v", err)
	}

	deniedPage, err := s.Query.ListDiscoverableCandidates(ctx, recruiter, 1, nil)
	must(t, err)
	if len(deniedPage.Candidates) != 0 {
		t.Fatal("denied candidate in discovery")
	}

	delete(auth.deny, target.CandidateID)
	document, err := s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	must(t, err)
	if document.Card.CandidateID != target.CandidateID {
		t.Fatal("wrong projection")
	}

	page, err := s.Query.ListDiscoverableCandidates(ctx, recruiter, 1, nil)
	must(t, err)
	if len(page.Candidates) != 1 || page.Candidates[0].CreatedAt.IsZero() {
		t.Fatal("discovery projection lacks cursor timestamp")
	}

	auth.fail = true
	_, err = s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	if !errors.Is(err, domain.ErrDependency) {
		t.Fatalf("dependency failure granted access: %v", err)
	}

	_, err = s.Query.GetMyProfile(ctx, target.ActorID)
	must(t, err)
	auth.fail = false
	target = current(t, repos, target)
	_, err = s.Profile.ArchiveProfile(ctx, target.ActorID, target.CandidateID, target.ExpectedProfileVersion)
	must(t, err)
	_, err = s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("archived profile exposed")
	}
}

type failedOutbox struct{ err error }

func (o failedOutbox) Create(context.Context, event.Message) error { return o.err }

func TestOutboxFailureRollsBackAggregateAndProfileGuard(t *testing.T) {
	services, repositories, _, clock, _ := setup(t)
	target := create(t, services)
	expectedError := errors.New("outbox unavailable")
	service, err := candidateprofile.NewService(candidateprofile.Dependencies{
		Access:            candidateaccess.New(repositories.Profiles(), repositories.Resumes(), repositories.ResumeVersions(), clock),
		Events:            eventadapter.NewProfileRecorder(idgen.NewUUID(), clock, failedOutbox{err: expectedError}),
		Creations:         creationservice.New(repositories.CreationRequests(), repositories.Profiles(), repositories.Experiences(), repositories.Educations()),
		Fingerprints:      fingerprint.Fingerprint{},
		Profiles:          repositories.Profiles(),
		Experiences:       repositories.Experiences(),
		Educations:        repositories.Educations(),
		Skills:            repositories.Skills(),
		Preferences:       repositories.Preferences(),
		ResumePreferences: repositories.ResumePreferences(),
		Transactions:      repositories.Transactions(),

		Clock: clock,
		IDs:   idgen.NewUUID(),
	})
	must(t, err)
	ctx := context.Background()
	_, err = service.SetSkills(ctx,
		target.ActorID, target.CandidateID, target.ExpectedProfileVersion,
		1,
		[]skillset.Skill{{
			Key:         "go",
			DisplayName: "Go",
		}},
	)
	if !errors.Is(err, expectedError) {
		t.Fatalf("unexpected result: %v", err)
	}
	profile, err := repositories.Profiles().Get(ctx, target.CandidateID)
	must(t, err)
	skills, err := repositories.Skills().Get(ctx, target.CandidateID)
	must(t, err)
	if profile.Version != target.ExpectedProfileVersion || skills.Version != 1 || len(skills.Skills) != 0 {
		t.Fatal("failed outbox write committed part of the command")
	}
}
