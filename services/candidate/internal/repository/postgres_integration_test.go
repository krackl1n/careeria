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
	event "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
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

func TestPostgresRepositories(t *testing.T) {
	client := database(t)
	repos, err := app.New(&app.Dependencies{Postgres: client})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	cid, identityID := uuid.New(), uuid.New()
	p, err := profile.New(cid, identityID, profile.Presentation{
		DisplayName: "Candidate",
		Links: []profile.Link{{
			Label: "Site",
			URL:   "https://example.com",
		}},
	}, now)
	must(t, err)
	requestID := uuid.New()
	must(t, repos.Profiles().Create(ctx, p, requestID, "profile-hash"))
	stored, err := repos.Profiles().Get(ctx, cid)
	must(t, err)
	_, hash, err := repos.CreationRequests().Get(ctx, "profile", requestID)
	must(t, err)
	if hash != "profile-hash" || stored.ID != cid {
		t.Fatal("profile idempotency metadata lost")
	}

	if err := repos.Profiles().Create(ctx, p, uuid.New(), "different"); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("duplicate identity: %v", err)
	}

	_, err = repos.Profiles().Get(ctx, uuid.New())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing profile: %v", err)
	}

	loaded, err := repos.Profiles().GetByIdentity(ctx, identityID)
	must(t, err)
	if len(loaded.Presentation.Links) != 1 {
		t.Fatal("links lost")
	}

	must(t, p.RevisePresentation(profile.Presentation{
		DisplayName: "Changed",
		Links: []profile.Link{{
			Label: "New",
			URL:   "https://new.example",
		}, {
			Label: "Other",
			URL:   "https://other.example",
		}},
	}, now.Add(time.Second)))
	must(t, repos.Profiles().Update(ctx, p, 1))
	if err := repos.Profiles().Update(ctx, p, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale profile: %v", err)
	}

	must(t, p.RevisePresentation(profile.Presentation{DisplayName: "Changed"}, now.Add(2*time.Second)))
	must(t, repos.Profiles().Update(ctx, p, 2))
	loaded, err = repos.Profiles().Get(ctx, cid)
	must(t, err)
	if len(loaded.Presentation.Links) != 0 {
		t.Fatal("links not removed")
	}

	skills, err := skillset.New(cid, now)
	must(t, err)
	must(t, repos.Skills().Create(ctx, skills))
	must(t, skills.SetSkills([]skillset.Skill{{
		Key:         "Go",
		DisplayName: "Go",
	}, {
		Key:         "SQL",
		DisplayName: "SQL",
	}}, now))
	must(t, repos.Skills().Update(ctx, skills, 1))
	must(t, skills.SetSkills([]skillset.Skill{{
		Key:         "Go",
		DisplayName: "Golang",
	}}, now))
	must(t, repos.Skills().Update(ctx, skills, 2))
	sk, err := repos.Skills().Get(ctx, cid)
	must(t, err)
	if len(sk.Skills) != 1 || sk.Skills[0].DisplayName != "Golang" {
		t.Fatal("skills replacement lost")
	}

	pref, err := preferences.New(cid, now)
	must(t, err)
	must(t, repos.Preferences().Create(ctx, pref))
	zero, maximum := preferences.Amount{
		MinorUnits: 0,
		Specified:  true,
	}, preferences.Amount{
		MinorUnits: 12345,
		Specified:  true,
	}
	must(t, pref.ReviseCareerPlan(preferences.CareerPlan{
		DesiredRoles:    []string{"Engineer"},
		SeniorityLevels: []preferences.SeniorityLevel{preferences.SenioritySenior},
		EmploymentTypes: []preferences.EmploymentType{preferences.EmploymentFullTime},
		WorkFormats:     []preferences.WorkFormat{preferences.WorkRemote},
		Relocation:      preferences.RelocationNotAllowed,
		Compensation: preferences.Compensation{
			Minimum:  zero,
			Maximum:  maximum,
			Currency: "USD",
			Period:   "MONTH",
		},
	}, now))
	must(t, repos.Preferences().Update(ctx, pref, 1))
	pr, err := repos.Preferences().Get(ctx, cid)
	must(t, err)
	if !pr.CareerPlan.Compensation.Minimum.Specified || pr.CareerPlan.Compensation.Maximum.MinorUnits != 12345 || len(pr.CareerPlan.SeniorityLevels) != 1 || pr.CareerPlan.SeniorityLevels[0] != preferences.SenioritySenior || pr.CareerPlan.Relocation != preferences.RelocationNotAllowed {
		t.Fatal("decimal compensation lost")
	}

	rp, err := resumepreference.New(cid, now)
	must(t, err)
	must(t, repos.ResumePreferences().Create(ctx, rp))
	start := time.Date(2020, time.February, 29, 0, 0, 0, 0, time.UTC)
	exp, err := experience.New(uuid.New(), cid, experience.Employment{
		CompanyName: "Company",
		Title:       "Engineer",
		StartedOn:   start,
	}, now)
	must(t, err)
	expRequest := uuid.New()
	must(t, repos.Experiences().Create(ctx, exp, expRequest, "experience-hash"))
	expStored, err := repos.Experiences().Get(ctx, exp.ID)
	must(t, err)
	_, h, err := repos.CreationRequests().Get(ctx, "experience", expRequest)
	must(t, err)
	if h != "experience-hash" || expStored.Employment.StartedOn != start {
		t.Fatal("experience date/idempotency lost")
	}

	end := time.Date(2022, time.March, 1, 0, 0, 0, 0, time.UTC)
	expDetails := exp.Employment
	expDetails.EndedOn = end
	must(t, exp.CorrectEmployment(expDetails, now))
	must(t, repos.Experiences().Update(ctx, exp, 1))
	edu, err := education.New(uuid.New(), cid, education.Studies{
		Institution: "University",
		StartedOn:   start,
	}, now)
	must(t, err)
	eduRequest := uuid.New()
	must(t, repos.Educations().Create(ctx, edu, eduRequest, "education-hash"))
	ed, err := repos.Educations().Get(ctx, edu.ID)
	must(t, err)
	_, hash, err = repos.CreationRequests().Get(ctx, "education", eduRequest)
	must(t, err)
	if hash != "education-hash" || !ed.Studies.EndedOn.IsZero() {
		t.Fatal("nullable dates lost")
	}

	must(t, edu.ReviseStudies(education.Studies{Institution: "Other"}, now))
	must(t, repos.Educations().Update(ctx, edu, 1))
	own, err := repos.Reader().GetOwn(ctx, identityID)
	must(t, err)
	if own.Profile.ID != cid || len(own.Experiences) != 1 || len(own.Educations) != 1 || own.Skills.Version != 3 || !own.Preferences.CareerPlan.Compensation.Minimum.Specified {
		t.Fatalf("own projection incomplete: %+v", own)
	}

	if own.Experiences[0].Employment.Title != exp.Employment.Title || own.Experiences[0].Employment.StartedOn != start || own.Experiences[0].Employment.EndedOn.IsZero() || own.Experiences[0].Employment.EndedOn != end {
		t.Fatal("experience projection lost employment details")
	}
	if own.Educations[0].Studies.Institution != edu.Studies.Institution || !own.Educations[0].Studies.StartedOn.IsZero() {
		t.Fatal("education projection lost nullable study details")
	}
	if !own.Preferences.CareerPlan.Compensation.Maximum.Specified || own.Preferences.CareerPlan.Compensation.Minimum.MinorUnits != 0 || own.Preferences.CareerPlan.Compensation.Maximum.MinorUnits != 12345 {
		t.Fatal("preference projection changed compensation units or nullability")
	}

	_, err = repos.Reader().GetDiscoverable(ctx, cid)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("private profile leaked: %v", err)
	}

	must(t, p.ChangeVisibility(profile.Recruiters, profile.Hidden, now.Add(3*time.Second)))
	must(t, repos.Profiles().Update(ctx, p, 3))
	doc, err := repos.Reader().GetDiscoverable(ctx, cid)
	must(t, err)
	if doc.Card.CandidateID != cid || len(doc.Experiences) != 1 {
		t.Fatal("document projection incomplete")
	}

	if doc.Experiences[0].Details.Title != exp.Employment.Title || len(doc.Educations) != 1 || doc.Educations[0].Details.Institution != edu.Studies.Institution || len(doc.Card.Skills) != 1 || doc.Card.Skills[0].DisplayName != "Golang" {
		t.Fatal("discoverable projection did not preserve child data")
	}

	page, err := repos.Reader().ScanDiscoverable(ctx, 1, nil)
	must(t, err)
	if len(page.Candidates) != 1 {
		t.Fatal("discovery failed")
	}

	res, err := resume.New(uuid.New(), cid, "CV", "en", now)
	must(t, err)
	rrid := uuid.New()
	must(t, repos.Resumes().Create(ctx, res, rrid, "resume-hash"))
	_, err = repos.Resumes().Get(ctx, res.ID)
	must(t, err)
	_, _, err = repos.CreationRequests().Get(ctx, "resume", rrid)
	must(t, err)
	ver, err := resumeversion.New(uuid.New(), res.ID, uuid.New(), 1, "upload-hash", "cv.pdf", now)
	must(t, err)
	must(t, repos.ResumeVersions().Create(ctx, ver))
	_, err = repos.ResumeVersions().GetByOperation(ctx, ver.OperationID)
	must(t, err)
	fileID := uuid.New()
	must(t, ver.BindFile(fileID, now))
	must(t, repos.ResumeVersions().Update(ctx, ver, 1))
	must(t, ver.StartChecking(now))
	must(t, repos.ResumeVersions().Update(ctx, ver, 2))
	must(t, ver.MarkReady(resumeversion.Metadata{
		MIMEType:  "application/pdf",
		SizeBytes: 123,
		Checksum:  "checksum",
	}, now))
	must(t, repos.ResumeVersions().Update(ctx, ver, 3))
	vs, err := repos.ResumeVersions().Get(ctx, ver.ID)
	must(t, err)
	if vs.Verified.SizeBytes != 123 {
		t.Fatal("verified metadata lost")
	}

	must(t, res.ActivateVersion(ver, now))
	must(t, repos.Resumes().Update(ctx, res, 1))
	must(t, rp.SetPrimary(res, ver, now))
	must(t, repos.ResumePreferences().Update(ctx, rp, 1))
	rs, err := repos.ResumePreferences().Get(ctx, cid)
	must(t, err)
	if *rs.PrimaryResumeID != res.ID {
		t.Fatal("primary lost")
	}

	ordinal, err := repos.Resumes().LastOrdinal(ctx, res.ID)
	must(t, err)
	if ordinal != 1 {
		t.Fatal("ordinal lost")
	}

	resumes, err := repos.Reader().ListResumes(ctx, cid, false, 10, nil)
	must(t, err)
	if len(resumes.Resumes) != 1 {
		t.Fatal("ready resume missing")
	}

	versions, err := repos.Reader().ListVersions(ctx, res.ID, 10, nil)
	must(t, err)
	if len(versions.Versions) != 1 || versions.Versions[0].Verified == nil {
		t.Fatal("version projection lost metadata")
	}

	other, err := resume.New(uuid.New(), cid, "Other", "en", now)
	must(t, err)
	must(t, repos.Resumes().Create(ctx, other, uuid.New(), "other"))
	_, err = client.Executor(ctx).Exec(ctx, "UPDATE public.resumes SET active_version_id=$1 WHERE id=$2", ver.ID, other.ID)
	if err == nil {
		t.Fatal("foreign active version accepted")
	}

	rollback := errors.New("rollback test")
	err = repos.Transactions().Do(ctx, func(tx context.Context) error {
		_, err := repos.Profiles().GuardActive(tx, cid, identityID, 4, now.Add(4*time.Second))
		if err != nil {
			return err
		}

		if err := repos.Experiences().Delete(tx, exp.ID, cid, 2); err != nil {
			return err
		}

		if err := repos.Outbox().Create(tx, event.Message{
			ID:               uuid.New(),
			EventID:          uuid.New(),
			AggregateID:      cid,
			AggregateType:    "CandidateProfile",
			AggregateVersion: 5,
			EventType:        "CandidateProfileChanged",
			Payload:          json.RawMessage(`{}`),
			OccurredAt:       now,
		}); err != nil {
			return err
		}

		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}

	loaded, err = repos.Profiles().Get(ctx, cid)
	must(t, err)
	if loaded.Version != 4 {
		t.Fatal("guard survived rollback")
	}

	_, err = repos.Experiences().Get(ctx, exp.ID)
	must(t, err)
	var count int
	must(t, client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE aggregate_id=$1", cid).Scan(&count))
	if count != 0 {
		t.Fatal("outbox survived rollback")
	}

	job, err := cleanup.New(uuid.New(), ver.ID, uuid.New(), ver.OperationID, &fileID, "DELETED", now)
	must(t, err)
	must(t, repos.CleanupJobs().Create(ctx, job))
	claim := func(at time.Time, lease time.Duration) []*cleanup.Job {
		var jobs []*cleanup.Job
		must(t, repos.Transactions().Do(ctx, func(tx context.Context) error {
			var err error
			jobs, err = repos.CleanupJobs().LockPending(tx, 10, at)
			if err != nil {
				return err
			}
			for _, job := range jobs {
				expected := job.Version
				if err := job.Claim(uuid.New(), at, lease); err != nil {
					return err
				}
				if err := repos.CleanupJobs().Update(tx, job, expected); err != nil {
					return err
				}
			}
			return nil
		}))
		return jobs
	}
	jobs := claim(now, time.Second)
	if len(jobs) != 1 || jobs[0].UploadOperationID != ver.OperationID {
		t.Fatal("cleanup claim lost operation")
	}
	oldToken := *jobs[0].LeaseToken
	jobs = claim(now.Add(2*time.Second), time.Minute)
	if len(jobs) != 1 || *jobs[0].LeaseToken == oldToken {
		t.Fatal("expired lease not reclaimed")
	}
	if err := jobs[0].Complete(oldToken, now.Add(3*time.Second)); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale cleanup token: %v", err)
	}
	expected := jobs[0].Version
	must(t, jobs[0].Retry(*jobs[0].LeaseToken, now.Add(3*time.Second), now.Add(4*time.Second), "FILE_UNAVAILABLE"))
	must(t, repos.CleanupJobs().Update(ctx, jobs[0], expected))
	jobs = claim(now.Add(4*time.Second), time.Minute)
	expected = jobs[0].Version
	must(t, jobs[0].Complete(*jobs[0].LeaseToken, now.Add(5*time.Second)))
	must(t, repos.CleanupJobs().Update(ctx, jobs[0], expected))

	if err := repos.Educations().Delete(ctx, edu.ID, cid, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatal("stale delete accepted")
	}

	must(t, repos.Educations().Delete(ctx, edu.ID, cid, 2))
}
