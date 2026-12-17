package domain

import "errors"

var (
	ErrNotFound         = errors.New("file resource not found")
	ErrAlreadyExists    = errors.New("file resource already exists")
	ErrInvalid          = errors.New("invalid file data")
	ErrConflict         = errors.New("file version changed")
	ErrState            = errors.New("file operation is not allowed in current state")
	ErrForbidden        = errors.New("file resource belongs to another service")
	ErrOperationReused  = errors.New("file operation ID was reused with different attributes")
	ErrExpired          = errors.New("upload session has expired")
	ErrObjectVersion    = errors.New("file checks refer to another object version")
	ErrChecksIncomplete = errors.New("required file checks have not passed")
	ErrContentRejected  = errors.New("file content does not satisfy its purpose policy")
	ErrRetained         = errors.New("file is retained by bindings or a protected operation")
	ErrLeaseLost        = errors.New("file cleanup lease is no longer current")
)
