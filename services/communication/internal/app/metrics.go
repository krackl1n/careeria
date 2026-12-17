package app

import (
	"fmt"

	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/metrics"
)

func (a *App) Metrics() (*metrics.Component, error) {
	if a.metrics != nil {
		return a.metrics, nil
	}
	component, err := metrics.New(a.dependencies.Config.Metrics)
	if err != nil {
		return nil, fmt.Errorf("initialize communication metrics: %w", err)
	}
	a.metrics = component
	return component, nil
}

func (a *App) GRPCMetrics() (*interceptor.Metrics, error) {
	if a.grpcMetrics != nil {
		return a.grpcMetrics, nil
	}
	component, err := a.Metrics()
	if err != nil {
		return nil, err
	}
	metrics, err := interceptor.NewMetrics(
		interceptor.MetricsConfig{Namespace: component.Namespace(), Subsystem: "grpc"},
		component.Registry(),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize communication grpc metrics: %w", err)
	}
	a.grpcMetrics = metrics
	return metrics, nil
}
