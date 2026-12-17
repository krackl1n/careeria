package identity

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var ErrDirectoryUnavailable = errors.New("identity directory RPC is not available")

type UnavailableDirectory struct{}

func (UnavailableDirectory) RequireIdentity(context.Context, uuid.UUID) error {
	return ErrDirectoryUnavailable
}
