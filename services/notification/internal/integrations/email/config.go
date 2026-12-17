package email

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
)

type Config struct {
	Enabled    bool
	Host       string
	Port       int
	From       string
	Username   string
	Password   string
	RequireTLS bool
	Timeout    time.Duration
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.Host) == "" || c.Port < 1 || c.Port > 65535 || c.Timeout <= 0 {
		return fmt.Errorf("SMTP host, valid port and positive timeout are required")
	}
	from, err := mail.ParseAddress(c.From)
	if err != nil || from.Address != c.From || strings.ContainsAny(c.From, "\r\n") {
		return fmt.Errorf("invalid SMTP sender")
	}
	if (c.Username == "") != (c.Password == "") || c.Username != "" && !c.RequireTLS {
		return fmt.Errorf("SMTP authentication requires both credentials and STARTTLS")
	}
	return nil
}
