package domain

import "errors"

var (
	ErrForbidden            = errors.New("assessment action is forbidden")
	ErrInvalid              = errors.New("invalid assessment data")
	ErrState                = errors.New("operation is not allowed in the current assessment state")
	ErrVersionConflict      = errors.New("assessment aggregate version changed")
	ErrImmutable            = errors.New("assessment data is immutable")
	ErrExpired              = errors.New("assessment deadline has been reached")
	ErrNotExpired           = errors.New("assessment deadline has not been reached")
	ErrNotPublished         = errors.New("assessment revision is not published")
	ErrNotFound             = errors.New("assessment resource not found")
	ErrScope                = errors.New("assessment resource belongs to another scope")
	ErrNotReady             = errors.New("assessment evaluation inputs are not ready")
	ErrAlreadyExists        = errors.New("assessment resource already exists")
	ErrUnsupportedAlgorithm = errors.New("assessment scoring algorithm is not supported")
	ErrUnsupportedLanguage  = errors.New("assessment execution language is not supported")
	ErrOperationMismatch    = errors.New("assessment runner operation does not match")
	ErrResultConflict       = errors.New("assessment submission already has a different terminal result")
	ErrReviewerNotAssigned  = errors.New("assessment reviewer is not assigned")
	ErrLeaseLost            = errors.New("assessment runner job lease is no longer valid")
)
