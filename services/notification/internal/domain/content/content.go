package content

import (
	"fmt"
	"strings"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Message struct {
	Subject string
	Body    string
}

func (m Message) Validate() error {
	if strings.TrimSpace(m.Body) == "" {
		return fmt.Errorf("%w: rendered body is empty", domain.ErrInvalid)
	}
	return nil
}

type Parameters map[string]string
