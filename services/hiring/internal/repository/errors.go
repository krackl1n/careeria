package repository

import "errors"

var (
	ErrInvalid       = errors.New("invalid persistence data")
	ErrAlreadyExists = errors.New("record already exists")
	ErrUnavailable   = errors.New("hiring storage is unavailable")
)
