package observability

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.27.0"
	"go.opentelemetry.io/otel/trace"
	"personal/ai-go-gateway/internal/config"
)

// OTelProvider manages OpenTelemetry exporters and providers.
type OTelProvider struct {
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
	config         config.ObservabilityConfig
	
	// Loss counters
	droppedSpans   int64
	droppedMetrics int64
}

// NewOTelProvider creates and initializes OpenTelemetry providers.
func NewOTelProvider(ctx context.Context, cfg config.ObservabilityConfig) (*OTelProvider, error) {
	provider := &OTelProvider{
		config: cfg,
	}

	// Initialize trace provider
	if err := provider.initTraceProvider(ctx); err != nil {
		return nil, fmt.Errorf("failed to initialize trace provider: %w", err)
	}

	// Initialize meter provider
	if err := provider.initMeterProvider(ctx); err != nil {
		return nil, fmt.Errorf("failed to initialize meter provider: %w", err)
	}

	// Set global providers
	otel.SetTracerProvider(provider.tracerProvider)
	otel.SetMeterProvider(provider.meterProvider)
	
	// Set propagator for distributed tracing
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return provider, nil
}

// initTraceProvider initializes the trace provider with OTLP exporter.
func (p *OTelProvider) initTraceProvider(ctx context.Context) error {
	// Create OTLP trace exporter
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(p.config.CollectorEndpoint),
		otlptracegrpc.WithInsecure(), // Use WithTLSCredentials in production
		otlptracegrpc.WithTimeout(5*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to create trace exporter: %w", err)
	}

	// Create trace provider with buffering
	p.tracerProvider = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter,
			sdktrace.WithMaxQueueSize(2048),        // Buffer up to 2048 spans
			sdktrace.WithBatchTimeout(5*time.Second), // Export every 5 seconds
			sdktrace.WithMaxExportBatchSize(512),   // Export up to 512 spans at once
		),
		sdktrace.WithResource(defaultResource()),
	)

	return nil
}

// initMeterProvider initializes the meter provider with Prometheus exporter.
func (p *OTelProvider) initMeterProvider(ctx context.Context) error {
	// Create Prometheus exporter for metrics
	prometheusExporter, err := prometheus.New()
	if err != nil {
		return fmt.Errorf("failed to create Prometheus exporter: %w", err)
	}

	// Create OTLP metric exporter (optional, for sending to collector)
	otlpExporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithEndpoint(p.config.CollectorEndpoint),
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithTimeout(5*time.Second),
	)
	if err != nil {
		// Log but don't fail if OTLP exporter setup fails
		fmt.Printf("Warning: failed to create OTLP metric exporter: %v\n", err)
		otlpExporter = nil
	}

	// Create meter provider
	options := []sdkmetric.Option{
		sdkmetric.WithReader(prometheusExporter),
		sdkmetric.WithResource(defaultResource()),
	}
	
	if otlpExporter != nil {
		periodicReader := sdkmetric.NewPeriodicReader(otlpExporter,
			sdkmetric.WithInterval(10*time.Second),
		)
		options = append(options, sdkmetric.WithReader(periodicReader))
	}

	p.meterProvider = sdkmetric.NewMeterProvider(options...)

	return nil
}

// Shutdown gracefully shuts down the providers.
func (p *OTelProvider) Shutdown(ctx context.Context) error {
	var errs []error

	if p.tracerProvider != nil {
		if err := p.tracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("trace provider shutdown: %w", err))
		}
	}

	if p.meterProvider != nil {
		if err := p.meterProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("meter provider shutdown: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}

	return nil
}

// Tracer returns a tracer for the given name.
func (p *OTelProvider) Tracer(name string) trace.Tracer {
	return p.tracerProvider.Tracer(name)
}

// Meter returns a meter for the given name.
func (p *OTelProvider) Meter(name string) metric.Meter {
	return p.meterProvider.Meter(name)
}

// GetDroppedSpansCount returns the number of dropped spans.
func (p *OTelProvider) GetDroppedSpansCount() int64 {
	return p.droppedSpans
}

// GetDroppedMetricsCount returns the number of dropped metrics.
func (p *OTelProvider) GetDroppedMetricsCount() int64 {
	return p.droppedMetrics
}

// Helper functions

func defaultResource() *resource.Resource {
	return resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName("ai-go-gateway"),
		semconv.ServiceVersion("1.0.0"),
		attribute.String("environment", "development"),
	)
}

