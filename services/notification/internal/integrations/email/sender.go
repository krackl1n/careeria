package email

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

type Sender struct{ config Config }

func New(c Config) (*Sender, error) {
	if !c.Enabled {
		return nil, domain.ErrUnsupportedChannel
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Sender{config: c}, nil
}

func (s *Sender) Send(ctx context.Context, jobID uuid.UUID, to recipient.Email, message content.Message) (string, error) {
	if jobID == uuid.Nil || strings.ContainsAny(message.Subject, "\r\n") || message.Validate() != nil {
		return "", domain.ErrInvalid
	}
	if _, err := recipient.NewEmail(to.IdentityID, to.Address); err != nil {
		return "", err
	}
	return s.send(ctx, jobID, to.Address, message)
}

// SendVerification targets the unverified address from Identity, not a directory lookup.
func (s *Sender) SendVerification(ctx context.Context, id uuid.UUID, address, code string) error {
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Address != address || id == uuid.Nil || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		return domain.ErrInvalid
	}
	_, err = s.send(ctx, id, address, content.Message{Subject: "Подтверждение почты Careeria", Body: "Код подтверждения Careeria: " + code + "\nЕсли вы не запрашивали код, проигнорируйте это письмо."})
	return err
}
func (s *Sender) send(ctx context.Context, jobID uuid.UUID, address string, message content.Message) (string, error) {
	cfg := s.config
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		return "", fmt.Errorf("connect SMTP: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return "", err
	}

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return "", err
	}
	defer client.Close()
	if cfg.RequireTLS {
		if err := client.StartTLS(&tls.Config{ServerName: cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return "", err
		}
	}
	if cfg.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)); err != nil {
			return "", err
		}
	}
	if err := client.Mail(cfg.From); err != nil {
		return "", classify(err, false)
	}
	if err := client.Rcpt(address); err != nil {
		return "", classify(err, false)
	}
	data, err := client.Data()
	if err != nil {
		return "", classify(err, false)
	}
	id := jobID.String() + "@" + cfg.From[strings.LastIndexByte(cfg.From, '@')+1:]
	if _, err := data.Write(encode(id, cfg.From, address, message)); err != nil {
		return "", err
	}
	if err := data.Close(); err != nil {
		return "", classify(err, true)
	}
	return id, nil
}

func classify(err error, submitted bool) error {
	var reply *textproto.Error
	if errors.As(err, &reply) {
		if reply.Code >= 500 {
			return domain.ErrDeliveryRejected
		}
		return fmt.Errorf("temporary SMTP failure (%d)", reply.Code)
	}
	if submitted {
		return domain.ErrDeliveryUnknown
	}
	return err
}

func encode(id, from, to string, message content.Message) []byte {
	var wire strings.Builder
	fmt.Fprintf(&wire, "From: %s\r\nTo: %s\r\nDate: %s\r\nMessage-ID: <%s>\r\n", from, to, time.Now().UTC().Format(time.RFC1123Z), id)
	fmt.Fprintf(&wire, "Subject: %s\r\n", mime.BEncoding.Encode("UTF-8", message.Subject))
	wire.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(message.Body))
	for len(encoded) > 0 {
		size := min(len(encoded), 76)
		wire.WriteString(encoded[:size])
		wire.WriteString("\r\n")
		encoded = encoded[size:]
	}
	return []byte(wire.String())
}
