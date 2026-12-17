package email

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

func TestConfigValidate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		change  func(*Config)
		invalid bool
	}{
		{name: "local capture", change: func(c *Config) {}},
		{name: "authenticated STARTTLS", change: func(c *Config) { c.Username = "name"; c.Password = "password"; c.RequireTLS = true }},
		{name: "missing password", change: func(c *Config) { c.Username = "name"; c.RequireTLS = true }, invalid: true},
		{name: "cleartext credentials", change: func(c *Config) { c.Username = "name"; c.Password = "password" }, invalid: true},
		{name: "injected sender", change: func(c *Config) { c.From += "\r\nTo: other@example.invalid" }, invalid: true},
		{name: "missing host", change: func(c *Config) { c.Host = "" }, invalid: true},
		{name: "missing timeout", change: func(c *Config) { c.Timeout = 0 }, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Config{Enabled: true, Host: "mailpit", Port: 1025, From: "sender@example.invalid", Timeout: time.Second}
			tc.change(&c)
			if err := c.Validate(); (err != nil) != tc.invalid {
				t.Fatalf("validate SMTP: %v", err)
			}
		})
	}
}

func TestEncode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message content.Message
	}{
		{name: "unicode", message: content.Message{Subject: "Приглашение", Body: "Вас пригласили в компанию."}},
		{name: "long body", message: content.Message{Subject: "Subject", Body: strings.Repeat("Текст\n", 4096)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encode("id@example.invalid", "sender@example.invalid", "peer@example.invalid", tc.message)
			parsed, err := mail.ReadMessage(bytes.NewReader(encoded))
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Header.Get("Message-ID") != "<id@example.invalid>" {
				t.Fatal("missing message ID")
			}
			subject, err := (&mime.WordDecoder{}).DecodeHeader(parsed.Header.Get("Subject"))
			if err != nil || subject != tc.message.Subject {
				t.Fatalf("subject: %q, %v", subject, err)
			}
			body, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, parsed.Body))
			if err != nil || string(body) != tc.message.Body {
				t.Fatalf("body did not round trip: %v", err)
			}
		})
	}
}

func TestSend(t *testing.T) {
	for _, tc := range []struct{ name, subject, address string }{
		{name: "header injection", subject: "Subject\r\nBcc: other@example.invalid", address: "peer@example.invalid"},
		{name: "invalid recipient", subject: "Subject", address: "invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sender, err := New(Config{Enabled: true, Host: "127.0.0.1", Port: 1025, From: "sender@example.invalid", Timeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			_, err = sender.Send(t.Context(), uuid.New(), recipient.Email{IdentityID: uuid.New(), Address: tc.address}, content.Message{Subject: tc.subject, Body: "Body"})
			if !errors.Is(err, domain.ErrInvalid) {
				t.Fatalf("invalid message: %v", err)
			}
		})
	}
}

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		submitted bool
		want      error
	}{
		{name: "permanent", err: &textproto.Error{Code: 550}, want: domain.ErrDeliveryRejected},
		{name: "temporary", err: &textproto.Error{Code: 451}, submitted: true},
		{name: "lost acknowledgement", err: io.EOF, submitted: true, want: domain.ErrDeliveryUnknown},
		{name: "connection interrupted", err: io.EOF, want: io.EOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := classify(tc.err, tc.submitted)
			if tc.want == nil {
				if err == nil || errors.Is(err, domain.ErrDeliveryRejected) || errors.Is(err, domain.ErrDeliveryUnknown) {
					t.Fatalf("temporary error: %v", err)
				}
			} else if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
