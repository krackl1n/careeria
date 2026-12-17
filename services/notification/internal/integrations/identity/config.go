package identity

import (
	"fmt"
	"strings"
	"time"
)

type Config struct {
	Enabled      bool
	Timeout      time.Duration
	ServiceToken string
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("identity recipient lookup timeout must be positive")
	}
	if c.ServiceToken == "" || strings.ContainsAny(c.ServiceToken, " \t\r\n") {
		return fmt.Errorf("identity recipient service token is required and must not contain whitespace")
	}
	return nil
}
