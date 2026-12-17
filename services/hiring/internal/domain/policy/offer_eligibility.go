package policy

import (
	"fmt"

	"github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
)

type OfferEligibilityPolicy struct{}

func NewOfferEligibilityPolicy() *OfferEligibilityPolicy {
	return &OfferEligibilityPolicy{}
}

func (p *OfferEligibilityPolicy) CanInitiateOffer(
	app *application.JobApplication,
	interviews []*interview.Interview,
) error {
	if app == nil {
		return ErrNilApplication
	}

	if app.CurrentStage != application.StageInterview {
		return fmt.Errorf("%w: application is in stage %s", ErrInvalidStageForOffer, app.CurrentStage)
	}

	for _, it := range interviews {
		if it == nil || it.ApplicationID != app.ID || it.Status != interview.StatusCompleted {
			continue
		}
		for _, feedback := range it.Feedbacks {
			if feedback.Validate() != nil {
				continue
			}
			for _, participant := range it.Participants {
				if participant.UserID == feedback.InterviewerUserID && participant.Role.CanEvaluate() {
					return nil
				}
			}
		}
	}
	return ErrMissingCompletedInterview

}

func (p *OfferEligibilityPolicy) CanPrepareOffer(app *application.JobApplication, interviews []*interview.Interview) error {
	if app == nil {
		return ErrNilApplication
	}
	if app.CurrentStage != application.StageOfferPending {
		return p.CanInitiateOffer(app, interviews)
	}
	prepared := *app
	prepared.CurrentStage = application.StageInterview
	return p.CanInitiateOffer(&prepared, interviews)
}
