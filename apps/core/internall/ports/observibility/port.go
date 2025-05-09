package observibility

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/codes"
)

type Field map[string]interface{}

type Logger interface {
	Warn(msg string, args Field)
	Error(msg string, args Field)
	Info(msg string, args Field)
	Fatal(msg string, args Field)
	Debug(msg string, args Field)
	With(fields Field) Logger
	FromCtx(ctx context.Context) Logger
}

type Metrics interface {
	CounterInc(name string, labelValues ...string)
	CounterAdd(name string, value float64, labelValues ...string)
	GaugeSet(name string, value float64, labelValues ...string)
	GaugeInc(name string, value float64, labelValues ...string)
	GaugeDec(name string, value float64, labelValues ...string)
	HistogramObserve(name string, value float64, labelValues ...string)
	RegisterCounter(name, help string, labels ...string) error
	RegisterGauge(name, help string, labels ...string) error
	RegisterHistogram(name, help string, buckets []float64, labels ...string) error
	Handler() http.Handler
}
type Tracing interface {
	StartSpan(ctx context.Context, name string) (context.Context, Span)
	StartTrace(ctx context.Context, name string) (context.Context, Span)
	Shutdown(context.Context) error
	AddRequestDataToContext(r *http.Request) (context.Context, Span)
}

type Span interface {
	End()
	SetAttributes(opts map[string]string)
	SetStatus(code codes.Code, message string)
	RecordError(err error, opts map[string]string)
}

type Observibility struct {
	Logger  Logger
	Metrics Metrics
	Tracing Tracing
}
