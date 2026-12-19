package events

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
)

type Route struct {
	Topic          string
	EventType      string
	Revisions      []string
	EmailRevision  string
	RecipientField string
	Parameters     map[string]string
}

type Config struct {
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
	ProcessEvent(context.Context, string, uuid.UUID, string, []uuid.UUID, []uuid.UUID, content.Parameters, time.Time) error
	IgnoreEvent(context.Context, string, uuid.UUID, string) error
	QuarantineEvent(context.Context, string, string, int32, int64, string, string) error
}

type VerificationSender interface {
	SendVerification(context.Context, uuid.UUID, string, string) error
}
type Receipts interface {
	Apply(context.Context, source.Receipt, func(context.Context) error) error
}
type Consumer struct {
	sender       VerificationSender
	receipts     Receipts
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

func (c *Consumer) EnableVerification(sender VerificationSender, receipts Receipts) {
	c.sender = sender
	c.receipts = receipts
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

	if message.Topic == "identity.events" {
		if envelope.EventType != "EmailVerificationChallengeIssued" {
			return nil
		}
		if c.sender == nil || c.receipts == nil {
			return quarantine("VERIFICATION_NOT_CONFIGURED")
		}
		var v struct {
			ID      uuid.UUID `json:"challenge_id"`
			Address string    `json:"email"`
			Code    string    `json:"code"`
			Expires time.Time `json:"expires_at"`
		}
		if json.Unmarshal(envelope.Payload, &v) != nil || envelope.AggregateType != "email_verification_challenge" || v.ID == uuid.Nil || v.ID != envelope.AggregateID || v.Expires.IsZero() || len(v.Code) != 6 || strings.Trim(v.Code, "0123456789") != "" {
			return quarantine("INVALID_CHALLENGE")
		}
		parsed, err := mail.ParseAddress(v.Address)
		if err != nil || parsed.Address != v.Address || len(v.Address) > 320 {
			return quarantine("INVALID_ADDRESS")
		}
		now := time.Now().UTC()
		if !now.Before(v.Expires) {
			return c.service.IgnoreEvent(ctx, consumer, envelope.EventID, eventFingerprint)
		}
		receipt := source.Receipt{Consumer: consumer, EventID: envelope.EventID, Hash: eventFingerprint, Outcome: "SCHEDULED", ProcessedAt: now}
		return c.receipts.Apply(ctx, receipt, func(tx context.Context) error {
			return c.sender.SendVerification(tx, v.ID, v.Address, v.Code)
		})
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
