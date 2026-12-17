package readmodel

type AssignedPage struct {
	Assessments []AssignedAssessment
	Next        *TimeCursor
}
