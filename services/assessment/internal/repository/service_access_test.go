package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func TestAssignmentApplicationAuthority(t *testing.T) {
	for _, name := range []string{"candidate application mismatch does not create assignment"} {
		t.Run(name, func(t *testing.T) {
			f := newServices(t)
			source := f.published(t, false)
			f.external.invalidApplication = true
			_, err := f.sessions.AssignAssessment(t.Context(), f.external.recruiter, source.ID, f.external.candidateProfile, f.external.application, uuid.New(), nil, f.clock.value.Add(time.Hour))
			requireApplicationError(t, err, apperr.NotFound, "")
			var count int
			err = f.d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.assessment_sessions").Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("invalid application linked to assessment")
			}
		})
	}
}

func TestSessionAccessService(t *testing.T) {
	for _, tc := range []struct {
		name                string
		denied, unavailable bool
	}{
		{name: "outsider"},
		{name: "revoked rights", denied: true},
		{name: "authorization unavailable", unavailable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			id, _ := f.pendingService(t)
			actor := uuid.New()
			if tc.denied || tc.unavailable {
				actor = f.external.candidateIdentity
			}
			f.external.denied = tc.denied
			f.external.unavailable = tc.unavailable
			_, err := f.sessions.GetSessionDetails(t.Context(), actor, id)
			kind := apperr.NotFound
			if tc.unavailable {
				kind = apperr.Unavailable
			}
			requireApplicationError(t, err, kind, "")
			_, err = f.sessions.GetAssessmentReport(t.Context(), f.external.candidateIdentity, id, 10, nil)
			requireApplicationError(t, err, kind, "")
		})
	}
}

func TestManualReviewService(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		finalize, unassigned, invalidRubric bool
	}{
		{name: "before submitted"},
		{name: "unassigned reviewer", finalize: true, unassigned: true},
		{name: "invalid rubric", finalize: true, invalidRubric: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			source := f.published(t, true)
			ext := f.external
			current, err := f.sessions.AssignAssessment(t.Context(), ext.recruiter, source.ID, ext.candidateProfile, ext.application, uuid.New(), ext.reviewers, f.clock.value.Add(time.Hour))
			requireError(t, err, nil)
			details, err := f.sessions.StartSession(t.Context(), ext.candidateIdentity, current.ID, current.Version)
			requireError(t, err, nil)
			current = details.Session
			if tc.finalize {
				current, err = f.sessions.FinalizeSession(t.Context(), ext.candidateIdentity, current.ID, current.Version)
				requireError(t, err, nil)
			}
			actor := ext.reviewers[0]
			if tc.unassigned {
				actor = ext.recruiter
			}
			scores := []grading.ReviewScore{{CriterionKey: "quality", Score: 10000}}
			if tc.invalidRubric {
				scores[0].CriterionKey = "unknown"
			}
			_, _, err = f.sessions.SubmitManualReview(t.Context(), actor, current.ID, uuid.New(), current.Version, scores, "")
			kind := apperr.FailedPrecondition
			if tc.invalidRubric {
				kind = apperr.InvalidArgument
			}
			requireApplicationError(t, err, kind, "")
			stored, err := f.d.sessions.GetByID(t.Context(), current.ID)
			requireError(t, err, nil)
			if stored.Version != current.Version {
				t.Fatal("failed review changed session guard")
			}
		})
	}
}

func TestUpdateTemplateService(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{name: "rename"},
		{name: "stale version", stale: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ext := f.external
			parent, _, err := f.templates.CreateTemplate(t.Context(), ext.recruiter, ext.company, uuid.New(), "Draft", revision.Configuration{})
			requireError(t, err, nil)
			expected := parent.Version
			if tc.stale {
				expected++
			}
			updated, err := f.templates.UpdateTemplate(t.Context(), ext.recruiter, parent.ID, expected, "Renamed")
			if tc.stale {
				requireApplicationError(t, err, apperr.Aborted, "")
				return
			}
			requireError(t, err, nil)
			unchanged, err := f.templates.UpdateTemplate(t.Context(), ext.recruiter, parent.ID, updated.Version, "Renamed")
			requireError(t, err, nil)
			if unchanged.Version != updated.Version {
				t.Fatal("no-op rename increased version")
			}
		})
	}
}
