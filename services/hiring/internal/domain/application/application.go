package application

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

type Submission struct {
	ResumeID        string
	ResumeVersionID string
	ResumeTitle     string
	CoverLetter     string
}

type VacancySnapshot struct{ VacancyTitle, CompanyName, CompanyID string }
type JobApplication struct {
	VacancySnapshot
	SubmissionRevision int64
	ReviewCompanyID    string
	ReviewStatus       string
	ReviewVacancyTitle string
	Submission
	ID           uuid.UUID
	VacancyID    uuid.UUID
	CandidateID  uuid.UUID
	CurrentStage PipelineStage
	Version      int64
	History      []StageTransition
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func New(
	id uuid.UUID,
	vacancyID uuid.UUID,
	candidateID uuid.UUID,
	actorID uuid.UUID,
	now time.Time,
) (*JobApplication, error) {
	if now.IsZero() {
		return nil, ErrInvalidTime
	}
	if id == uuid.Nil {
		return nil, ErrEmptyID
	}
	if vacancyID == uuid.Nil {
		return nil, ErrEmptyVacancyID
	}
	if candidateID == uuid.Nil {
		return nil, ErrEmptyCandidateID
	}
	if actorID == uuid.Nil {
		return nil, ErrEmptyActorID
	}

	initialTransition, err := NewStageTransition(
		"",
		StageApplied,
		actorID,
		"application submitted",
		now,
	)
	if err != nil {
		return nil, err
	}

	app := &JobApplication{
		ID:           id,
		VacancyID:    vacancyID,
		CandidateID:  candidateID,
		CurrentStage: StageApplied,
		Version:      1,
		CreatedAt:    now,
		UpdatedAt:    now,
		History: []StageTransition{
			initialTransition,
		},
	}

	return app, nil
}

func (a *JobApplication) InterviewAllowed() bool {
	return a.ReviewStatus == "" || a.ReviewStatus == "APPROVED"
}

func (a *JobApplication) ChangeStage(
	targetStage PipelineStage,
	actorID uuid.UUID,
	reason string,
	now time.Time,
) error {
	if err := a.checkTime(now); err != nil {
		return err
	}
	if actorID == uuid.Nil {
		return ErrEmptyActorID
	}

	if (targetStage == StageInterview && !a.InterviewAllowed()) || !a.CurrentStage.CanTransitionTo(targetStage) {
		return fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStageTransition, a.CurrentStage, targetStage)
	}

	return a.addTransition(targetStage, actorID, reason, now)
}

func (a *JobApplication) MarkInterview(actorID uuid.UUID, comment string, now time.Time) error {
	return a.ChangeStage(StageInterview, actorID, comment, now)
}

func (a *JobApplication) MarkOfferPending(actorID uuid.UUID, now time.Time) error {
	return a.ChangeStage(StageOfferPending, actorID, "offer initiated", now)
}

func (a *JobApplication) AdvanceFromAssessment(score int, actorID uuid.UUID, now time.Time) error {
	if a.CurrentStage != StageTechAssessment {
		return fmt.Errorf("%w: cannot advance from assessment while in stage %s", ErrInvalidStageTransition, a.CurrentStage)
	}

	reason := fmt.Sprintf("assessment passed with score %d", score)
	return a.ChangeStage(StageInterview, actorID, reason, now)
}

func (a *JobApplication) Reject(reason RejectReason, actorID uuid.UUID, now time.Time) error {
	if a.CurrentStage.IsTerminal() {
		return fmt.Errorf("%w: cannot reject application in stage %s", ErrTerminalStage, a.CurrentStage)
	}

	return a.ChangeStage(StageRejected, actorID, reason.EffectiveComment(), now)
}

func (a *JobApplication) Withdraw(actorID uuid.UUID, reason string, now time.Time) error {
	if a.CurrentStage.IsTerminal() {
		return fmt.Errorf("%w: cannot withdraw application in stage %s", ErrTerminalStage, a.CurrentStage)
	}

	if reason == "" {
		reason = "candidate withdrawn"
	}

	return a.ChangeStage(StageWithdrawn, actorID, reason, now)
}

func (a *JobApplication) addTransition(
	to PipelineStage,
	by uuid.UUID,
	reason string,
	now time.Time,
) error {
	transition, err := NewStageTransition(a.CurrentStage, to, by, reason, now)
	if err != nil {
		return err
	}

	a.History = append(a.History, transition)
	a.CurrentStage = to
	a.Version++
	a.UpdatedAt = now
	return nil
}

func (a *JobApplication) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", ErrVersionConflict, expected, a.Version)
	}
	return nil
}

func (a *JobApplication) checkTime(now time.Time) error {
	if now.IsZero() || now.Before(a.UpdatedAt) || a.Version < 1 || a.Version == math.MaxInt64 {
		return ErrInvalidTime
	}
	return nil
}
