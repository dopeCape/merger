package metrics

import (
	"fmt"
	"net/http"
	"sync"

	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	instance *PromoMetrics
	once     sync.Once
	mu       sync.Mutex
)

type PromoMetrics struct {
	mu         sync.RWMutex
	Counters   map[string]*prometheus.CounterVec
	Gauges     map[string]*prometheus.GaugeVec
	Histograms map[string]*prometheus.HistogramVec
}

func (m *PromoMetrics) Handler() http.Handler {
	return promhttp.Handler()
}
func (m *PromoMetrics) CounterInc(name string, labelValues ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if counter, ok := m.Counters[name]; ok {
		counter.WithLabelValues(labelValues...).Inc()
	}
}
func (m *PromoMetrics) CounterAdd(name string, value float64, lable ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if counter, ok := m.Counters[name]; ok {
		counter.WithLabelValues(lable...).Add(value)
	}
}
func (m *PromoMetrics) GaugeSet(name string, value float64, lable ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if gauge, ok := m.Gauges[name]; ok {
		gauge.WithLabelValues(lable...).Set(value)
	}
}

func (m *PromoMetrics) GaugeInc(name string, value float64, lable ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if gauge, ok := m.Gauges[name]; ok {
		gauge.WithLabelValues(lable...).Add(value)
	}
}
func (m *PromoMetrics) GaugeDec(name string, value float64, lable ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if gauge, ok := m.Gauges[name]; ok {
		gauge.WithLabelValues(lable...).Sub(value)
	}
}
func (m *PromoMetrics) HistogramObserve(name string, value float64, labelValues ...string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if gauge, ok := m.Histograms[name]; ok {
		gauge.WithLabelValues(labelValues...).Observe(value)
	}
}

func (m *PromoMetrics) RegisterCounter(name, help string, labels ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Counters[name]; ok {
		return fmt.Errorf("counter already registered")
	}
	counter := promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: name,
			Help: help,
		},
		labels,
	)
	m.Counters[name] = counter
	return nil
}

func (m *PromoMetrics) RegisterGauge(name, help string, labels ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Gauges[name]; ok {
		return fmt.Errorf("Gauge already registered")
	}
	gauge := promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: name,
			Help: help,
		},
		labels,
	)
	m.Gauges[name] = gauge
	return nil
}
func (m *PromoMetrics) RegisterHistogram(name, help string, buckets []float64, labels ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Histograms[name]; ok {
		return fmt.Errorf("Histogram already registered")
	}
	histogram := promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    name,
			Help:    help,
			Buckets: buckets,
		},
		labels,
	)
	m.Histograms[name] = histogram
	return nil
}

func NewPromoMetrics() obs.Metrics {
	mu.Lock()
	defer mu.Unlock()
	if instance == nil {
		instance = &PromoMetrics{
			Counters:   make(map[string]*prometheus.CounterVec),
			Gauges:     make(map[string]*prometheus.GaugeVec),
			Histograms: make(map[string]*prometheus.HistogramVec),
		}

	}
	return instance
}
