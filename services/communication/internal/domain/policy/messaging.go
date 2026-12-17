package policy

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Messaging struct {
	MaxTextRunes        int
	MaxAttachments      int
	MaxAttachmentBytes  int64
	EditWindow          time.Duration
	AllowedMIMETypes    []string
	AllowedFilePurposes []string
	EmojiCodes          []string
}

func (p Messaging) Validate() error {
	if p.MaxTextRunes < 1 || p.MaxAttachments < 1 || p.MaxAttachmentBytes < 1 || p.EditWindow <= 0 || len(p.AllowedMIMETypes) == 0 || len(p.AllowedFilePurposes) == 0 {
		return fmt.Errorf("%w: positive text, attachment and edit limits and MIME and purpose allowlists are required", domain.ErrInvalid)
	}

	return nil
}

func (p Messaging) RequireBody(text string, attachments int) error {
	if err := p.Validate(); err != nil {
		return err
	}

	if !utf8.ValidString(text) {
		return fmt.Errorf("%w: message content must be UTF-8", domain.ErrInvalid)
	}

	if utf8.RuneCountInString(text) > p.MaxTextRunes || attachments > p.MaxAttachments {
		return fmt.Errorf("%w: message content or attachment count exceeds policy", domain.ErrLimit)
	}

	if attachments < 0 || strings.TrimSpace(text) == "" && attachments == 0 {
		return fmt.Errorf("%w: message needs text or a file", domain.ErrInvalid)
	}

	return nil
}

func (p Messaging) RequireMIME(value string) error {
	if !slices.Contains(p.AllowedMIMETypes, value) {
		return fmt.Errorf("%w: attachment MIME is not allowed", domain.ErrInvalid)
	}

	return nil
}

func (p Messaging) RequireEmoji(code string) error {
	if !slices.Contains(p.EmojiCodes, code) {
		return fmt.Errorf("%w: reaction code is not configured", domain.ErrInvalid)
	}

	return nil
}
