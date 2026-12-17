package events

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

var verificationCode = regexp.MustCompile(`^[0-9]{6}$`)

type Route struct {
	Topic          string
	EventType      string
	Revisions      []string
	EmailRevision  string
	RecipientField string
	Parameters     map[string]string
}

type Config struct {
	VerificationTopic string
	Enabled           bool
	Consumer          kafka.ConsumerConfig
	MaxMessageBytes   int
	MaxRecipients     int
	ProcessingTimeout time.Duration
	Routes            []Route
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if err := c.Consumer.Validate(); err != nil {
		return err
	}
	if len(c.Routes) == 0 {
		return fmt.Errorf("enabled notification consumer requires explicit event routes")
	}
	if c.MaxMessageBytes < 1 || c.MaxRecipients < 1 || c.ProcessingTimeout <= 0 {
		return fmt.Errorf("notification event bounds must be positive")
	}
	seen := map[string]bool{}
	for _, r := range c.Routes {
		if strings.TrimSpace(r.Topic) == "" || strings.TrimSpace(r.EventType) == "" || strings.TrimSpace(r.RecipientField) == "" || len(r.Revisions) == 0 {
			return fmt.Errorf("notification route topic, event, recipient field and revisions are required")
		}
		found := false
		for _, topic := range c.Consumer.Topics {
			if topic == r.Topic {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("notification route topic is not consumed")
		}
		key := r.Topic + "\x00" + r.EventType
		if seen[key] {
			return fmt.Errorf("notification event route is duplicated")
		}
		seen[key] = true
		ids := map[uuid.UUID]bool{}
		for _, raw := range r.Revisions {
			id, err := uuid.Parse(raw)
			if err != nil || id == uuid.Nil || ids[id] {
				return fmt.Errorf("notification route has invalid revision")
			}
			ids[id] = true
		}
		if r.EmailRevision != "" {
			id, err := uuid.Parse(r.EmailRevision)
			if err != nil || id == uuid.Nil || ids[id] {
				return fmt.Errorf("notification route has invalid email revision")
			}
		}
		if len(r.Parameters) > 100 {
			return fmt.Errorf("notification route has too many parameters")
		}
		for key, path := range r.Parameters {
			if len(key) == 0 || len(key) > 100 || path == "" {
				return fmt.Errorf("notification route parameter is invalid")
			}
		}
	}
	return nil
}

type Service interface {
	SendVerification(context.Context, string, uuid.UUID, string, recipient.Email, string, time.Time) error
	ProcessEvent(context.Context, string, uuid.UUID, string, []uuid.UUID, []uuid.UUID, content.Parameters, time.Time) error
	IgnoreEvent(context.Context, string, uuid.UUID, string) error
	QuarantineEvent(context.Context, string, string, int32, int64, string, string) error
}

type Consumer struct {
	emailEnabled bool
	service      Service
	config       Config
}

func New(service Service, c Config, emailEnabled bool) (*Consumer, error) {
	if service == nil {
		return nil, fmt.Errorf("notification event service is required")
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Consumer{service: service, config: c, emailEnabled: emailEnabled}, nil
}

func (c *Consumer) Handle(parent context.Context, message kafka.ConsumedMessage) error {
	ctx, cancel := context.WithTimeout(parent, c.config.ProcessingTimeout)
	defer cancel()
	sum := sha256.Sum256(message.Value)
	hash := hex.EncodeToString(sum[:])
	consumer := c.config.Consumer.GroupID
	quarantine := func(reason string) error {
		return c.service.QuarantineEvent(ctx, consumer, message.Topic, message.Partition, message.Offset, hash, reason)
	}
	if len(message.Value) > c.config.MaxMessageBytes {
		return quarantine("MESSAGE_TOO_LARGE")
	}
	var envelope kafka.EventEnvelope
	if json.Unmarshal(message.Value, &envelope) != nil || envelope.EventID == uuid.Nil || envelope.EventType == "" || envelope.OccurredAt.IsZero() {
		return quarantine("INVALID_ENVELOPE")
	}
	eventFingerprint, err := eventHash(envelope)
	if err != nil {
		return quarantine("INVALID_PAYLOAD")
	}

	if c.config.VerificationTopic != "" && message.Topic == c.config.VerificationTopic && envelope.EventType == "EmailVerificationChallengeIssued" {
		var payload struct {
			EmailID uuid.UUID `json:"email_id"`
			Email   string    `json:"email"`
			Code    string    `json:"code"`
			Expires time.Time `json:"expires_at"`
		}
		if json.Unmarshal(envelope.Payload, &payload) != nil || !verificationCode.MatchString(payload.Code) || payload.Expires.IsZero() {
			return quarantine("INVALID_CHALLENGE")
		}
		address, err := recipient.NewEmail(payload.EmailID, payload.Email)
		if err != nil {
			return quarantine("INVALID_RECIPIENT")
		}
		return c.service.SendVerification(ctx, consumer, envelope.EventID, eventFingerprint, address, payload.Code, payload.Expires)
	}
	var route *Route
	for i := range c.config.Routes {
		r := &c.config.Routes[i]
		if r.Topic == message.Topic && r.EventType == envelope.EventType {
			route = r
			break
		}
	}
	if route == nil {
		return c.service.IgnoreEvent(ctx, consumer, envelope.EventID, eventFingerprint)
	}
	recipients, parameters, err := decode(envelope.Payload, *route, c.config.MaxRecipients)
	if err != nil {
		return quarantine("INVALID_PAYLOAD")
	}
	revisions := make([]uuid.UUID, len(route.Revisions))
	for i, raw := range route.Revisions {
		revisions[i] = uuid.MustParse(raw)
	}
	if c.emailEnabled && route.EmailRevision != "" {
		revisions = append(revisions, uuid.MustParse(route.EmailRevision))
	}
	err = c.service.ProcessEvent(ctx, consumer, envelope.EventID, eventFingerprint, recipients, revisions, parameters, envelope.OccurredAt)
	if err == nil {
		return nil
	}
	var application interface{ Category() string }
	if errors.As(err, &application) {
		switch application.Category() {
		case "invalid_argument", "already_exists", "not_found", "failed_precondition":
			return quarantine("EVENT_REJECTED")
		}
	}
	return fmt.Errorf("process routed notification event: %w", err)
}
