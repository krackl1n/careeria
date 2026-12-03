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
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/testutil"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/resumecleanup"
	"github.com/krackl1n/careeria/txmanager"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

type accessStub struct {
	deny map[uuid.UUID]bool
	fail bool
}

func (a *accessStub) Check(_ context.Context, r access.Request) (bool, error) {
	if a.fail {
		return false, errors.New("authorization offline")
	}
	return !a.deny[r.CandidateID], nil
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
func (f *fileStub) Begin(ctx context.Context, r file.UploadRequest) (file.BeginResult, error) {
	if err := noTransaction(ctx); err != nil {
		return file.BeginResult{}, err
	}
	o, ok := f.observations[r.OperationID]
	if !ok {
		o = file.Observation{Resolved: true, Exists: true, OperationID: r.OperationID, IdentityID: r.IdentityID, CandidateID: r.CandidateID, ResumeVersionID: r.ResumeVersionID, FileID: uuid.New(), Purpose: r.Purpose, Status: resumeversion.Uploading}
		f.observations[r.OperationID] = o
	}
	if f.lostBegin {
		f.lostBegin = false
		return file.BeginResult{}, errors.New("lost response")
	}
	return file.BeginResult{Observation: o, Upload: &file.UploadInstructions{URL: "https://files.example/upload", Method: "PUT", ExpiresAt: f.clock.Now().Add(time.Minute)}}, nil
}
func (f *fileStub) Complete(ctx context.Context, op uuid.UUID) (file.Observation, error) {
	if err := noTransaction(ctx); err != nil {
		return file.Observation{}, err
	}
	o := f.observations[op]
	o.Status = resumeversion.Ready
	o.BindingVerified = true
	o.Metadata = &resumeversion.Metadata{MIMEType: "application/pdf", SizeBytes: 123, Checksum: "verified"}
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
		return file.Observation{Resolved: true, Exists: false}, nil
	}
	return o, nil
}
func (f *fileStub) Release(ctx context.Context, r file.ReleaseRequest) error {
	if err := noTransaction(ctx); err != nil {
		return err
	}
	delete(f.observations, r.UploadOperationID)
	f.releases++
	return nil
}
func (f *fileStub) Download(ctx context.Context, _ file.DownloadRequest) (file.Download, error) {
	if err := noTransaction(ctx); err != nil {
		return file.Download{}, err
	}
	return file.Download{URL: "https://files.example/download", ExpiresAt: f.clock.Now().Add(time.Minute)}, nil
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func setup(t *testing.T) (*app.Services, *app.Repositories, *fileStub, *fixedClock, *accessStub) {
	t.Helper()
	client := testutil.Database(t)
	repos := app.NewRepositories(client)
	clock := &fixedClock{time.Now().UTC().Truncate(time.Microsecond)}
	files := &fileStub{clock: clock, observations: map[uuid.UUID]file.Observation{}}
	auth := &accessStub{deny: map[uuid.UUID]bool{}}
	services, err := app.NewServicesWithProviders(repos, files, auth, config.Limits{ProfileLinks: 10, Skills: 100, PreferenceItems: 20, ResumeMaxBytes: 10485760, ResumeMediaTypes: []string{"application/pdf"}, DownloadTTL: 5 * time.Minute}, resumecleanup.Policy{BatchSize: 100, Lease: time.Minute, RetryDelay: time.Second}, clock, idgen.NewUUID())
	must(t, err)
	return services, repos, files, clock, auth
}
func create(t *testing.T, s *app.Services) command.Target {
	t.Helper()
	actor := uuid.New()
	p, err := s.Profile.CreateProfile(context.Background(), command.CreateProfile{ActorID: actor, RequestID: uuid.New(), Details: profile.Details{DisplayName: "Candidate"}})
	must(t, err)
	return command.Target{ActorID: actor, CandidateID: p.Snapshot().ID, ExpectedProfileVersion: 1}
}
func current(t *testing.T, r *app.Repositories, target command.Target) command.Target {
	t.Helper()
	p, err := r.Profiles.Get(context.Background(), target.CandidateID)
	must(t, err)
	target.ExpectedProfileVersion = p.Snapshot().Version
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
	_, err = s.Profile.SetSkills(ctx, command.SetSkills{Target: foreign, ExpectedVersion: 1})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ownership bypass: %v", err)
	}
	request := command.AddExperience{Target: target, RequestID: uuid.New(), Details: experience.Details{CompanyName: "Company", Title: "Engineer", StartedOn: value.Date{Year: 2020, Month: time.January, Day: 1}}}
	added, err := s.Profile.AddExperience(ctx, request)
	must(t, err)
	again, err := s.Profile.AddExperience(ctx, request)
	must(t, err)
	if again.Experience.Snapshot().ID != added.Experience.Snapshot().ID || again.ProfileVersion != added.ProfileVersion {
		t.Fatal("retry duplicated child or guard")
	}
	request.Details.Title = "Other"
	_, err = s.Profile.AddExperience(ctx, request)
	if !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("key mismatch: %v", err)
	}
	target = current(t, repos, target)
	_, err = s.Profile.SetSkills(ctx, command.SetSkills{Target: target, ExpectedVersion: 2, Skills: []skillset.Skill{{Key: "go", DisplayName: "Go"}}})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected child conflict: %v", err)
	}
	if current(t, repos, target).ExpectedProfileVersion != target.ExpectedProfileVersion {
		t.Fatal("failed child CAS advanced profile")
	}
	p, err := s.Profile.ChangeJobSearchStatus(ctx, command.ChangeSearchStatus{Target: target, Status: profile.OpenToWork})
	must(t, err)
	target.ExpectedProfileVersion = p.Snapshot().Version
	p, err = s.Profile.UpdateProfile(ctx, command.UpdateProfile{Target: target, Patch: command.ProfilePatch{Headline: command.Field[string]{Set: true, Value: "Engineer"}}})
	must(t, err)
	if p.Snapshot().SearchStatus != profile.OpenToWork {
		t.Fatal("editing changed search status")
	}
	target.ExpectedProfileVersion = p.Snapshot().Version
	p, err = s.Profile.ArchiveProfile(ctx, target)
	must(t, err)
	target.ExpectedProfileVersion = p.Snapshot().Version
	_, err = s.Profile.SetSkills(ctx, command.SetSkills{Target: target, ExpectedVersion: 1})
	if !errors.Is(err, domain.ErrState) {
		t.Fatal("archived mutation accepted")
	}
	p, err = s.Profile.RestoreProfile(ctx, target)
	must(t, err)
	if p.Snapshot().Visibility != profile.Private || p.Snapshot().SearchStatus != profile.NotLooking {
		t.Fatal("restore republished profile")
	}
}
func TestResumeUseCases(t *testing.T) {
	s, repos, files, _, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	operation := uuid.New()
	begin := command.BeginResumeUpload{Target: target, OperationID: operation, Title: "CV", Language: "en", OriginalFilename: "cv.pdf"}
	files.lostBegin = true
	_, err := s.Resume.BeginResumeUpload(ctx, begin)
	if !errors.Is(err, domain.ErrDependency) {
		t.Fatalf("lost Begin: %v", err)
	}
	upload, err := s.Resume.BeginResumeUpload(ctx, begin)
	must(t, err)
	if len(files.observations) != 1 {
		t.Fatal("Begin retry duplicated external operation")
	}
	target = current(t, repos, target)
	ready, err := s.Resume.CompleteResumeUpload(ctx, command.CompleteUpload{Target: target, VersionID: upload.Version.Snapshot().ID, ExpectedVersion: upload.Version.Snapshot().Version})
	must(t, err)
	if ready.Version.Snapshot().Status != resumeversion.Ready || ready.Resume.Snapshot().ActiveVersionID == nil {
		t.Fatal("first ready not activated")
	}
	download, err := s.Query.GetResumeDownloadURL(ctx, target.ActorID, ready.Version.Snapshot().ID)
	must(t, err)
	if download.URL == "" {
		t.Fatal("missing download")
	}
	target = current(t, repos, target)
	next, err := s.Resume.BeginResumeVersionUpload(ctx, command.BeginVersionUpload{Target: target, ResumeID: ready.Resume.Snapshot().ID, ExpectedVersion: ready.Resume.Snapshot().Version, OperationID: uuid.New(), OriginalFilename: "new.pdf"})
	must(t, err)
	target = current(t, repos, target)
	next, err = s.Resume.CompleteResumeUpload(ctx, command.CompleteUpload{Target: target, VersionID: next.Version.Snapshot().ID, ExpectedVersion: next.Version.Snapshot().Version})
	must(t, err)
	if *next.Resume.Snapshot().ActiveVersionID != ready.Version.Snapshot().ID {
		t.Fatal("new upload replaced active version")
	}
	target = current(t, repos, target)
	id := ready.Resume.Snapshot().ID
	primary, err := s.Resume.SetPrimaryResume(ctx, command.SetPrimaryResume{Target: target, ResumeID: &id, ExpectedVersion: 1, ExpectedResumeVersion: next.Resume.Snapshot().Version, ExpectedDocumentVersion: ready.Version.Snapshot().Version})
	must(t, err)
	target = current(t, repos, target)
	deleted, err := s.Resume.DeleteResume(ctx, command.DeleteResume{Target: target, ResumeID: id, ExpectedVersion: next.Resume.Snapshot().Version, ExpectedPreferenceVersion: primary.Preference.Snapshot().Version})
	must(t, err)
	if deleted.Preference.Snapshot().PrimaryResumeID != nil {
		t.Fatal("deleted primary pointer survived")
	}
	_, err = s.Query.GetResumeDownloadURL(ctx, target.ActorID, ready.Version.Snapshot().ID)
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
	upload, err := s.Resume.BeginResumeUpload(ctx, command.BeginResumeUpload{Target: target, OperationID: uuid.New(), Title: "CV", OriginalFilename: "cv.pdf"})
	must(t, err)
	target = current(t, repos, target)
	vid := upload.Version.Snapshot().ID
	files.completeHook = func() {
		_, err := s.Resume.CancelResumeUpload(ctx, command.CancelUpload{ActorID: target.ActorID, CandidateID: target.CandidateID, VersionID: vid, ExpectedVersion: upload.Version.Snapshot().Version})
		must(t, err)
	}
	_, err = s.Resume.CompleteResumeUpload(ctx, command.CompleteUpload{Target: target, VersionID: vid, ExpectedVersion: upload.Version.Snapshot().Version})
	if !errors.Is(err, domain.ErrState) {
		t.Fatalf("late complete: %v", err)
	}
	v, err := repos.ResumeVersions.Get(ctx, vid)
	must(t, err)
	if v.Snapshot().Status != resumeversion.Cancelled {
		t.Fatal("late response revived attempt")
	}
	must(t, s.Cleanup.RunBatch(ctx))
}
func TestArchivedReconciliationAndUnknownCleanup(t *testing.T) {
	s, repos, files, clock, _ := setup(t)
	ctx := context.Background()
	target := create(t, s)
	upload, err := s.Resume.BeginResumeUpload(ctx, command.BeginResumeUpload{Target: target, OperationID: uuid.New(), Title: "CV", OriginalFilename: "cv.pdf"})
	must(t, err)
	target = current(t, repos, target)
	_, err = s.Profile.ArchiveProfile(ctx, target)
	must(t, err)
	_, err = files.Complete(ctx, upload.Version.Snapshot().OperationID)
	must(t, err)
	must(t, s.Resume.Reconcile(ctx, clock.Now(), 100))
	v, err := repos.ResumeVersions.Get(ctx, upload.Version.Snapshot().ID)
	must(t, err)
	if v.Snapshot().Status != resumeversion.Ready {
		t.Fatal("archived reconciliation stalled")
	}
	r, err := repos.Resumes.Get(ctx, upload.Resume.Snapshot().ID)
	must(t, err)
	if r.Snapshot().ActiveVersionID != nil {
		t.Fatal("archived reconciliation activated resume")
	}
	// A separate cancelled attempt keeps unknown remote outcomes retryable.
	target = create(t, s)
	upload, err = s.Resume.BeginResumeUpload(ctx, command.BeginResumeUpload{Target: target, OperationID: uuid.New(), Title: "CV", OriginalFilename: "cv.pdf"})
	must(t, err)
	_, err = s.Resume.CancelResumeUpload(ctx, command.CancelUpload{ActorID: target.ActorID, CandidateID: target.CandidateID, VersionID: upload.Version.Snapshot().ID, ExpectedVersion: upload.Version.Snapshot().Version})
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
	_, err = s.Profile.ChangeVisibility(ctx, command.ChangeVisibility{Target: target, Visibility: profile.Recruiters, Contacts: profile.Hidden})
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
	// The owner's read remains available without a recruiter authorization dependency.
	_, err = s.Query.GetMyProfile(ctx, target.ActorID)
	must(t, err)
	auth.fail = false
	target = current(t, repos, target)
	_, err = s.Profile.ArchiveProfile(ctx, target)
	must(t, err)
	_, err = s.Query.GetCandidateProfile(ctx, recruiter, target.CandidateID)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("archived profile exposed")
	}
}
