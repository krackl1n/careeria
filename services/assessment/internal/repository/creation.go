package repository

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func ValidateCreation(id uuid.UUID, hash string) error {
	if id == uuid.Nil || strings.TrimSpace(hash) == "" {
		return fmt.Errorf("creation receipt: %w", ErrInvalid)
	}

	return nil
}
