package observibility

import (
	"github.com/dopeCape/merger/internall/adapters/observibility/logger"
	"github.com/dopeCape/merger/internall/adapters/observibility/metrics"
	"github.com/dopeCape/merger/internall/adapters/observibility/tracer"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
)

type ObservibilityOpts struct {
	IsProduction bool
	Ip           string
	Service      string
}

func NewObservability(opts ObservibilityOpts) *obs.Observibility {
	return &obs.Observibility{
		Logger:  logger.NewZapLogger(opts.IsProduction),
		Tracing: tracer.NewOptlTracer(opts.Service, opts.Ip),
		Metrics: metrics.NewPromoMetrics(),
	}
}
