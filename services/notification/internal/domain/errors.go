package domain

import "errors"

var (
	ErrDeliveryRejected   = errors.New("delivery rejected by provider")
	ErrDeliveryUnknown    = errors.New("provider acknowledgement unknown")
	ErrEmailUnavailable   = errors.New("recipient has no usable email")
	ErrInvalid            = errors.New("invalid notification data")
	ErrNotFound           = errors.New("notification resource not found")
	ErrAlreadyExists      = errors.New("notification resource already exists")
	ErrConflict           = errors.New("notification version changed")
	ErrState              = errors.New("notification operation is not allowed in current state")
	ErrLeaseLost          = errors.New("notification lease is no longer current")
	ErrForbidden          = errors.New("notification access denied")
	ErrLimit              = errors.New("notification limit exceeded")
	ErrUnsupportedChannel = errors.New("notification channel is not enabled")
)
