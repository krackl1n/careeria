package assessmentview

import (
	"time"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

func toDomain(m row) (readmodel.AssignedAssessment, error) {
	current, err := toSession(m)
	if err != nil {
		return readmodel.AssignedAssessment{}, err
	}

	return readmodel.AssignedAssessment{
		Session: current,
		Overview: readmodel.Overview{
			TemplateID:       m.TemplateID,
			Title:            m.Title,
			AssessmentType:   assessmenttype.Type(m.AssessmentType),
			TimeLimit:        time.Duration(m.TimeLimit) * time.Minute,
			PassingThreshold: score.Percentage(m.Threshold),
		},
	}, nil
}
