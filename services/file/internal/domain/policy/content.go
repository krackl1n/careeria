package policy

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
)

type Content struct {
	MaxSizeBytes     int64
	AllowedMIMETypes []string
	SecurityChecks   []check.Type
}

func (p Content) Validate() error {
	if p.MaxSizeBytes <= 0 || len(p.AllowedMIMETypes) == 0 {
		return fmt.Errorf("%w: purpose requires size and MIME policies", domain.ErrInvalid)
	}
	seen := map[check.Type]bool{}
	for _, kind := range p.SecurityChecks {
		if !kind.Valid() || seen[kind] {
			return fmt.Errorf("%w: invalid or repeated required security check", domain.ErrInvalid)
		}
		seen[kind] = true
	}
	for _, mime := range p.AllowedMIMETypes {
		if err := content.ValidateMIMEType(mime); err != nil {
			return fmt.Errorf("purpose MIME policy: %w", err)
		}
	}
	return nil
}

func (p Content) RequireContent(actual content.Metadata) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := actual.Validate(); err != nil {
		return err
	}
	allowed := false
	for _, mime := range p.AllowedMIMETypes {
		if mime == actual.MIMEType {
			allowed = true
			break
		}
	}
	if !allowed || actual.SizeBytes > p.MaxSizeBytes {
		return fmt.Errorf("%w: verified type or size is not allowed for this purpose", domain.ErrContentRejected)
	}
	return nil
}

func (p Content) RequireChecks(fileID uuid.UUID, objectVersionID string, checks []*check.Check) error {
	if err := p.Validate(); err != nil {
		return err
	}
	required := map[check.Type]bool{check.MIME: true, check.Size: true, check.Checksum: true}
	for _, kind := range p.SecurityChecks {
		required[kind] = true
	}
	found := map[check.Type]bool{}
	for _, result := range checks {
		if result == nil || !result.Type.Valid() || found[result.Type] {
			return fmt.Errorf("%w: checks must be nonempty and unique by type", domain.ErrInvalid)
		}
		if err := result.RequirePassed(fileID, objectVersionID); err != nil {
			return err
		}
		found[result.Type] = true
	}
	for kind := range required {
		if !found[kind] {
			return fmt.Errorf("%w: %s result is required", domain.ErrChecksIncomplete, kind)
		}
	}
	return nil
}

func (p Content) RequiredChecks() []check.Type {
	result := []check.Type{check.MIME, check.Size, check.Checksum}
	seen := map[check.Type]bool{check.MIME: true, check.Size: true, check.Checksum: true}
	for _, kind := range p.SecurityChecks {
		if !seen[kind] {
			result = append(result, kind)
			seen[kind] = true
		}
	}
	return result
}

func (p Content) Evaluate(kind check.Type, actual content.Metadata, declared content.Declaration) (check.Status, string, error) {
	if err := p.Validate(); err != nil {
		return "", "", err
	}
	if err := actual.Validate(); err != nil {
		return "", "", err
	}
	if err := declared.Validate(); err != nil {
		return "", "", err
	}
	switch kind {
	case check.MIME:
		for _, mime := range p.AllowedMIMETypes {
			if mime == actual.MIMEType {
				return check.Passed, "", nil
			}
		}
		return check.Failed, "MIME_NOT_ALLOWED", nil
	case check.Size:
		if actual.SizeBytes > p.MaxSizeBytes {
			return check.Failed, "SIZE_EXCEEDED", nil
		}
		if declared.SizeBytes != nil && *declared.SizeBytes != actual.SizeBytes {
			return check.Failed, "SIZE_MISMATCH", nil
		}
		return check.Passed, "", nil
	case check.Checksum:
		if declared.SHA256 != "" && !strings.EqualFold(actual.SHA256, declared.SHA256) {
			return check.Failed, "CHECKSUM_MISMATCH", nil
		}
		return check.Passed, "", nil
	default:
		return "", "", fmt.Errorf("%w: security check requires a scanner result", domain.ErrInvalid)
	}
}
