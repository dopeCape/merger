package tracer

import (
	"context"
	"log"
	"net/http"
	"sync"

	"github.com/dopeCape/merger/internall/ports/observibility"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	once     sync.Once
	instance *Tracer
	mu       sync.Mutex
)

type Tracer struct {
	tracer   trace.Tracer
	shutdown func(context.Context) error
}

type Span struct {
	span trace.Span
}

func (t *Tracer) Shutdown(ctx context.Context) error {
	return t.shutdown(ctx)

}
func (t *Tracer) StartSpan(ctx context.Context, name string) (context.Context, observibility.Span) {
	ctx, span := t.tracer.Start(ctx, name)

	return ctx, &Span{span}
}

func (t *Tracer) StartTrace(ctx context.Context, name string) (context.Context, observibility.Span) {
	var spanCtx context.Context
	var span trace.Span

	if trace.SpanContextFromContext(ctx).IsValid() {
		spanCtx, span = t.tracer.Start(ctx, name, trace.WithSpanKind(trace.SpanKindServer))
	} else {
		spanCtx, span = t.tracer.Start(ctx, name,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithNewRoot())
	}
	return spanCtx, &Span{span}
}
func (t *Tracer) AddRequestDataToContext(r *http.Request) (context.Context, observibility.Span) {
	ctx := r.Context()
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(r.Header))
	ctx, span := t.StartTrace(ctx, "http_request")
	span.SetAttributes(
		map[string]string{
			"http.method":     r.Method,
			"http.url":        r.URL.String(),
			"http.host":       r.Host,
			"http.user_agent": r.UserAgent(),
			"http.request_id": r.Header.Get("X-Request-ID"),
		},
	)
	requestID := r.Header.Get("X-Request-ID")
	if requestID != "" {
		bag := baggage.FromContext(ctx)
		member, err := baggage.NewMember("request_id", requestID)
		if err == nil {
			bag, _ = bag.SetMember(member)
			ctx = baggage.ContextWithBaggage(ctx, bag)
		}
	}
	return ctx, span
}

func (s *Span) End() {
	s.span.End()
}

func (s *Span) SetStatus(code codes.Code, message string) {
	s.span.SetStatus(code, message)
}

func (s *Span) RecordError(err error, opts map[string]string) {
	s.SetAttributes(opts)
	s.span.RecordError(err)
}

func (s *Span) SetAttributes(opts map[string]string) {
	attrs := convertToOptlField(opts)
	s.span.SetAttributes(attrs...)
}

func initOptl(service string, ip string) func(context.Context) error {
	exporter, err := otlptracehttp.New(
		context.Background(),
		//TODO: move to env.
		otlptracehttp.WithEndpoint("localhost:4318"),
		// TODO: move to  secure in production
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		log.Fatalf("Failed to create exporter: %v", err)
	}

	res, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(service),
			attribute.String("ip", ip),
		),
	)
	if err != nil {
		log.Fatalf("Failed to create resource: %v", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter), //	sdktrace.WithMaxExportBatchSize(10),	sdktrace.WithBatchTimeout(1*time.Second)),

		sdktrace.WithResource(res),
		//TODO: add loggic to switch to a ParentBased sampler in production
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tp)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func(ctx context.Context) error {
		return tp.Shutdown(ctx)
	}
}

func NewOptlTracer(service, ip string) *Tracer {
	mu.Lock()
	defer mu.Unlock()

	if instance == nil {
		shutdown := initOptl(service, ip)
		tracer := otel.Tracer(service)
		instance = &Tracer{tracer, shutdown}
	}

	return instance
}

func convertToOptlField(metadata map[string]string) []attribute.KeyValue {
	var optlFields = make([]attribute.KeyValue, 0, len(metadata))
	for k, v := range metadata {
		optlFields = append(optlFields, attribute.String(k, v))
	}
	return optlFields
}
