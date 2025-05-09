package logger

import (
	"context"
	"os"
	"sync"

	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	once     sync.Once
	mu       sync.Mutex
	instance *ZapLogger
)

type ZapLogger struct {
	logger *zap.Logger
}

func (l *ZapLogger) Info(msg string, metadata obs.Field) {
	l.logger.Info(msg, l.ToZapField(metadata)...)
}
func (l *ZapLogger) Debug(msg string, metadata obs.Field) {
	l.logger.Debug(msg, l.ToZapField(metadata)...)
}
func (l *ZapLogger) Error(msg string, metadata obs.Field) {
	l.logger.Error(msg, l.ToZapField(metadata)...)
}
func (l *ZapLogger) Warn(msg string, metadata obs.Field) {
	l.logger.Warn(msg, l.ToZapField(metadata)...)
}
func (l *ZapLogger) Fatal(msg string, metadata obs.Field) {
	l.logger.Fatal(msg, l.ToZapField(metadata)...)
}
func (l *ZapLogger) With(fields obs.Field) obs.Logger {
	zapFields := l.ToZapField(fields)
	logger := l.logger.With(zapFields...)
	return &ZapLogger{logger: logger}
}

func (l *ZapLogger) FromCtx(ctx context.Context) obs.Logger {
	attributes := l.getAttributes(ctx)
	if attributes != nil {
		return l.With(attributes)
	}
	return l
}

func (l *ZapLogger) SetAttributes(ctx context.Context, attributes obs.Field) context.Context {
	return context.WithValue(ctx, "fields", attributes)
}

func (l *ZapLogger) getAttributes(ctx context.Context) obs.Field {
	return ctx.Value("fields").(obs.Field)
}

func (l *ZapLogger) ToZapField(metadata obs.Field) []zap.Field {
	var zapFields = make([]zap.Field, 0, len(metadata))
	for k, v := range metadata {
		zapFields = append(zapFields, zap.Any(k, v))
	}
	return zapFields
}

func NewZapLogger(isProduction bool) obs.Logger {
	mu.Lock()
	defer mu.Unlock()
	if instance == nil {
		var config zap.Config
		if isProduction {
			config = zap.NewProductionConfig()
			config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		} else {
			config = zap.NewDevelopmentConfig()
			config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		logger, err := config.Build()
		if err != nil {
			//TODO: Better fallback logger
			// Fallback to basic logger if we can't build the configured one
			core := zapcore.NewCore(
				zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()),
				zapcore.AddSync(os.Stdout),
				zapcore.InfoLevel,
			)
			logger = zap.New(core)
		}
		instance = &ZapLogger{
			logger: logger,
		}
	}
	return instance
}
