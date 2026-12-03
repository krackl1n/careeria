package repository_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/testutil"
)

func database(t *testing.T) *postgres.Client { return testutil.Database(t) }
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestPostgresRepositories(t *testing.T) {
	client := database(t)
	repos := app.NewRepositories(client)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	cid, identityID := uuid.New(), uuid.New()
	p, err := profile.New(cid, identityID, profile.Details{DisplayName: "Candidate", Links: []profile.Link{{Label: "Site", URL: "https://example.com"}}}, now)
	must(t, err)
	requestID := uuid.New()
	must(t, repos.Profiles.Create(ctx, p, requestID, "profile-hash"))
	stored, hash, err := repos.Profiles.GetByCreateRequest(ctx, requestID)
	must(t, err)
	if hash != "profile-hash" || stored.Snapshot().ID != cid {
		t.Fatal("profile idempotency metadata lost")
	}
	if err := repos.Profiles.Create(ctx, p, uuid.New(), "different"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate identity: %v", err)
	}
	_, err = repos.Profiles.Get(ctx, uuid.New())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing profile: %v", err)
	}
	loaded, err := repos.Profiles.GetByIdentity(ctx, identityID)
	must(t, err)
	if len(loaded.Snapshot().Details.Links) != 1 {
		t.Fatal("links lost")
	}
	must(t, p.Update(1, profile.Details{DisplayName: "Changed", Links: []profile.Link{{Label: "New", URL: "https://new.example"}, {Label: "Other", URL: "https://other.example"}}}, now.Add(time.Second)))
	must(t, repos.Profiles.Update(ctx, p, 1))
	if err := repos.Profiles.Update(ctx, p, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale profile: %v", err)
	}
	must(t, p.Update(2, profile.Details{DisplayName: "Changed"}, now.Add(2*time.Second)))
	must(t, repos.Profiles.Update(ctx, p, 2))
	loaded, err = repos.Profiles.Get(ctx, cid)
	must(t, err)
	if len(loaded.Snapshot().Details.Links) != 0 {
		t.Fatal("links not removed")
	}
	skills, err := skillset.New(cid, now)
	must(t, err)
	must(t, repos.Skills.Create(ctx, skills))
	must(t, skills.Replace(1, []skillset.Skill{{Key: "Go", DisplayName: "Go"}, {Key: "SQL", DisplayName: "SQL"}}, now))
	must(t, repos.Skills.Update(ctx, skills, 1))
	must(t, skills.Replace(2, []skillset.Skill{{Key: "Go", DisplayName: "Golang"}}, now))
	must(t, repos.Skills.Update(ctx, skills, 2))
	sk, err := repos.Skills.Get(ctx, cid)
	must(t, err)
	if len(sk.Snapshot().Skills) != 1 || sk.Snapshot().Skills[0].DisplayName != "Golang" {
		t.Fatal("skills replacement lost")
	}
	pref, err := preferences.New(cid, now)
	must(t, err)
	must(t, repos.Preferences.Create(ctx, pref))
	zero, maximum := preferences.Amount(0), preferences.Amount(12345)
	must(t, pref.Replace(1, preferences.Details{DesiredRoles: []string{"Engineer"}, Compensation: preferences.Compensation{Minimum: &zero, Maximum: &maximum, Currency: "USD", Period: "MONTH"}}, now))
	must(t, repos.Preferences.Update(ctx, pref, 1))
	pr, err := repos.Preferences.Get(ctx, cid)
	must(t, err)
	if pr.Snapshot().Details.Compensation.Minimum == nil || *pr.Snapshot().Details.Compensation.Maximum != 12345 {
		t.Fatal("decimal compensation lost")
	}
	rp, err := resumepreference.New(cid, now)
	must(t, err)
	must(t, repos.ResumePreferences.Create(ctx, rp))
	start := value.Date{Year: 2020, Month: time.February, Day: 29}
	exp, err := experience.New(uuid.New(), cid, experience.Details{CompanyName: "Company", Title: "Engineer", StartedOn: start}, now)
	must(t, err)
	expRequest := uuid.New()
	must(t, repos.Experiences.Create(ctx, exp, expRequest, "experience-hash"))
	expStored, h, err := repos.Experiences.GetByCreateRequest(ctx, expRequest)
	must(t, err)
	if h != "experience-hash" || expStored.Snapshot().Details.StartedOn != start {
		t.Fatal("experience date/idempotency lost")
	}
	end := value.Date{Year: 2022, Month: time.March, Day: 1}
	expDetails := exp.Snapshot().Details
	expDetails.EndedOn = &end
	must(t, exp.Update(1, expDetails, now))
	must(t, repos.Experiences.Update(ctx, exp, 1))
	edu, err := education.New(uuid.New(), cid, education.Details{Institution: "University", StartedOn: &start}, now)
	must(t, err)
	eduRequest := uuid.New()
	must(t, repos.Educations.Create(ctx, edu, eduRequest, "education-hash"))
	ed, hash, err := repos.Educations.GetByCreateRequest(ctx, eduRequest)
	must(t, err)
	if hash != "education-hash" || ed.Snapshot().Details.EndedOn != nil {
		t.Fatal("nullable dates lost")
	}
	must(t, edu.Update(1, education.Details{Institution: "Other"}, now))
	must(t, repos.Educations.Update(ctx, edu, 1))
	own, err := repos.Reader.GetOwn(ctx, identityID)
	must(t, err)
	if own.Profile.ID != cid || len(own.Experiences) != 1 || len(own.Educations) != 1 || own.Skills.Version != 3 || own.Preferences.Details.Compensation.Minimum == nil {
		t.Fatalf("own projection incomplete: %+v", own)
	}
	_, err = repos.Reader.GetDiscoverable(ctx, cid)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("private profile leaked: %v", err)
	}
	must(t, p.ChangeVisibility(3, profile.Recruiters, profile.Hidden, now.Add(3*time.Second)))
	must(t, repos.Profiles.Update(ctx, p, 3))
	doc, err := repos.Reader.GetDiscoverable(ctx, cid)
	must(t, err)
	if doc.Card.CandidateID != cid || len(doc.Experiences) != 1 {
		t.Fatal("document projection incomplete")
	}
	page, err := repos.Reader.ScanDiscoverable(ctx, 1, nil)
	must(t, err)
	if len(page.Candidates) != 1 {
		t.Fatal("discovery failed")
	}
	// Round-trip Resume, Version and primary pointer; enforce composite FK ownership.
	res, err := resume.New(uuid.New(), cid, "CV", "en", now)
	must(t, err)
	rrid := uuid.New()
	must(t, repos.Resumes.Create(ctx, res, rrid, "resume-hash"))
	_, _, err = repos.Resumes.GetByCreateRequest(ctx, rrid)
	must(t, err)
	ver, err := resumeversion.New(uuid.New(), res.Snapshot().ID, uuid.New(), 1, "upload-hash", "cv.pdf", now)
	must(t, err)
	must(t, repos.ResumeVersions.Create(ctx, ver))
	_, err = repos.ResumeVersions.GetByOperation(ctx, ver.Snapshot().OperationID)
	must(t, err)
	fileID := uuid.New()
	must(t, ver.BindFile(1, fileID, now))
	must(t, repos.ResumeVersions.Update(ctx, ver, 1))
	must(t, ver.StartChecking(2, now))
	must(t, repos.ResumeVersions.Update(ctx, ver, 2))
	must(t, ver.MarkReady(3, resumeversion.Metadata{MIMEType: "application/pdf", SizeBytes: 123, Checksum: "checksum"}, now))
	must(t, repos.ResumeVersions.Update(ctx, ver, 3))
	vs, err := repos.ResumeVersions.Get(ctx, ver.Snapshot().ID)
	must(t, err)
	if vs.Snapshot().Verified.SizeBytes != 123 {
		t.Fatal("verified metadata lost")
	}
	must(t, res.ActivateVersion(1, ver, now))
	must(t, repos.Resumes.Update(ctx, res, 1))
	must(t, rp.SetPrimary(1, res, ver, now))
	must(t, repos.ResumePreferences.Update(ctx, rp, 1))
	rs, err := repos.ResumePreferences.Get(ctx, cid)
	must(t, err)
	if *rs.Snapshot().PrimaryResumeID != res.Snapshot().ID {
		t.Fatal("primary lost")
	}
	ordinal, err := repos.Resumes.LastOrdinal(ctx, res.Snapshot().ID)
	must(t, err)
	if ordinal != 1 {
		t.Fatal("ordinal lost")
	}
	resumes, err := repos.Reader.ListResumes(ctx, cid, false, 10, nil)
	must(t, err)
	if len(resumes.Resumes) != 1 {
		t.Fatal("ready resume missing")
	}
	versions, err := repos.Reader.ListVersions(ctx, res.Snapshot().ID, 10, nil)
	must(t, err)
	if len(versions.Versions) != 1 || versions.Versions[0].Verified == nil {
		t.Fatal("version projection lost metadata")
	}
	// Foreign version cannot become the active version even through raw SQL.
	other, err := resume.New(uuid.New(), cid, "Other", "en", now)
	must(t, err)
	must(t, repos.Resumes.Create(ctx, other, uuid.New(), "other"))
	_, err = client.Executor(ctx).Exec(ctx, "UPDATE public.resumes SET active_version_id=$1 WHERE id=$2", ver.Snapshot().ID, other.Snapshot().ID)
	if err == nil {
		t.Fatal("foreign active version accepted")
	}
	// Explicit rollback includes guard, child write and outbox.
	rollback := errors.New("rollback test")
	err = repos.Transactions.Do(ctx, func(tx context.Context) error {
		_, err := repos.Profiles.GuardActive(tx, cid, identityID, 4, now.Add(4*time.Second))
		if err != nil {
			return err
		}
		if err := repos.Experiences.Delete(tx, exp.Snapshot().ID, cid, 2); err != nil {
			return err
		}
		if err := repos.Outbox.Create(tx, event.Message{ID: uuid.New(), EventID: uuid.New(), AggregateID: cid, AggregateType: "CandidateProfile", AggregateVersion: 5, EventType: "CandidateProfileChanged", Payload: json.RawMessage(`{}`), OccurredAt: now}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	loaded, err = repos.Profiles.Get(ctx, cid)
	must(t, err)
	if loaded.Snapshot().Version != 4 {
		t.Fatal("guard survived rollback")
	}
	_, err = repos.Experiences.Get(ctx, exp.Snapshot().ID)
	must(t, err)
	var count int
	must(t, client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", cid).Scan(&count))
	if count != 0 {
		t.Fatal("outbox survived rollback")
	}
	// Cleanup lease and fencing; jobs retain original upload operation for recovery.
	job := resumecleanup.Job{ID: uuid.New(), ResumeVersionID: ver.Snapshot().ID, OperationID: uuid.New(), FileID: &fileID, Reason: "DELETED", CreatedAt: now}
	must(t, repos.Transactions.Do(ctx, func(tx context.Context) error { return repos.Cleanup.Enqueue(tx, job) }))
	jobs, err := repos.Cleanup.Claim(ctx, 10, now, time.Second)
	must(t, err)
	if len(jobs) != 1 || jobs[0].UploadOperationID != ver.Snapshot().OperationID {
		t.Fatal("cleanup claim lost operation")
	}
	oldToken := *jobs[0].LeaseToken
	jobs, err = repos.Cleanup.Claim(ctx, 10, now.Add(2*time.Second), time.Minute)
	must(t, err)
	if len(jobs) != 1 || *jobs[0].LeaseToken == oldToken {
		t.Fatal("expired lease not reclaimed")
	}
	if err := repos.Cleanup.Complete(ctx, job.ID, oldToken, now.Add(3*time.Second)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale cleanup token: %v", err)
	}
	must(t, repos.Cleanup.Retry(ctx, job.ID, *jobs[0].LeaseToken, now.Add(3*time.Second), now.Add(4*time.Second), "FILE_UNAVAILABLE"))
	jobs, err = repos.Cleanup.Claim(ctx, 10, now.Add(4*time.Second), time.Minute)
	must(t, err)
	must(t, repos.Cleanup.Complete(ctx, job.ID, *jobs[0].LeaseToken, now.Add(5*time.Second)))
	// Deleting independent records respects their own expected version.
	if err := repos.Educations.Delete(ctx, edu.Snapshot().ID, cid, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatal("stale delete accepted")
	}
	must(t, repos.Educations.Delete(ctx, edu.Snapshot().ID, cid, 2))
}
