package app

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/kafka"
	producermw "github.com/krackl1n/careeria/kafka/middleware/producer"
	"github.com/krackl1n/careeria/kafka/preset"
	"github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/company/internal/integrations/events"
	outboxrepo "github.com/krackl1n/careeria/services/company/internal/repository/outbox"
)

func (a *App) OutboxComponent(ctx context.Context) (runtime.Component, error) {
	d := a.dependencies
	cfg := d.Config
	metrics, err := a.Metrics()
	if err != nil {
		return nil, err
	}
	producerMetrics, err := producermw.NewMetrics(producermw.MetricsConfig{
		Registerer: metrics.Registry(),
		Namespace:  metrics.Namespace(),
		Subsystem:  "company_kafka_producer",
		Producer:   "company-outbox",
	})
	if err != nil {
		return nil, fmt.Errorf("initialize company producer metrics: %w", err)
	}
	middleware := preset.Producer(preset.ProducerConfig{
		Metrics:    producerMetrics,
		Logger:     d.Logger,
		Producer:   "company-outbox",
		Timeout:    &producermw.TimeoutConfig{Provider: producermw.StaticTimeout(cfg.Outbox.PublishTimeout)},
		Validation: producermw.ValidationConfig{Validator: producermw.DefaultEnvelopeValidator{RequireValue: true, MaxValueBytes: cfg.KafkaProducer.MaxMessageBytes}},
	})
	producer, err := kafka.NewProducer(cfg.KafkaProducer, kafka.WithProducerMiddleware(middleware...))
	if err != nil {
		return nil, fmt.Errorf("initialize company Kafka producer: %w", err)
	}
	d.Closer.Add(producer)
	relay := outboxrepo.NewRelay(d.Postgres, cfg.OutboxLease, cfg.OutboxRetryDelay)
	publisher := events.NewPublisher(producer, cfg.EventsTopic)
	worker, err := outbox.New(cfg.Outbox, relay, publisher, d.Logger)
	if err != nil {
		return nil, fmt.Errorf("initialize company outbox: %w", err)
	}
	return runtime.NewContextComponent(ctx, worker)
}
