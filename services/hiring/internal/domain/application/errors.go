package application

import "errors"

var (
	ErrNotFound               = errors.New("job application not found")
	ErrEmptyID                = errors.New("application ID must not be empty")
	ErrEmptyVacancyID         = errors.New("vacancy ID must not be empty")
	ErrEmptyCandidateID       = errors.New("candidate ID must not be empty")
	ErrEmptyActorID           = errors.New("actor ID must not be empty")
	ErrInvalidStageTransition = errors.New("invalid stage transition")
	ErrTerminalStage          = errors.New("application is in terminal stage")
	ErrInvalidStage           = errors.New("invalid pipeline stage")
)

var ErrVersionConflict = errors.New("aggregate version changed")
var ErrInvalidTime = errors.New("invalid aggregate modification time")
var ErrActiveApplicationExists = errors.New("active application already exists")

var ErrIneligible = errors.New("candidate or vacancy is not eligible for an application")
