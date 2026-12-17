package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/krackl1n/careeria/kafka"
)

type Publisher struct {
	producer kafka.Publisher
	topic    string
}

func NewPublisher(producer kafka.Publisher, topic string) *Publisher {
	return &Publisher{producer: producer, topic: topic}
}

func (p *Publisher) Publish(ctx context.Context, event kafka.EventEnvelope) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal company event: %w", err)
	}
	return p.producer.Publish(ctx, kafka.Message{
		Topic: p.topic, Key: []byte(event.AggregateID.String()), Value: body,
		Headers: []kafka.Header{
			{Key: kafka.HeaderMessageID, Value: []byte(event.MessageID.String())},
			{Key: kafka.HeaderEventType, Value: []byte(event.EventType)},
		},
	})
}
