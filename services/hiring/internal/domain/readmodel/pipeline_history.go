package readmodel

import "github.com/krackl1n/careeria/services/hiring/internal/domain/application"

type PipelineHistory struct {
	Application *application.JobApplication
	Transitions []application.StageTransition
}
