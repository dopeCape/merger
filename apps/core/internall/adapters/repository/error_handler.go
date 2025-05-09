package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/dopeCape/merger/internall/ports/observibility"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) HandleError(
	resource string,
	operation string,
	err error,
	fields observibility.Field,
	span observibility.Span,
) error {
	if fields == nil {
		fields = observibility.Field{}
	}
	fields["error"] = err.Error()
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		wrappedErr := fmt.Errorf("%s not found: %w", resource, err)
		span.SetStatus(codes.Error, fmt.Sprintf("%s not found", resource))
		r.obs.Logger.Debug(fmt.Sprintf("%s not found during %s operation", resource, operation), fields)
		return wrappedErr
	case errors.Is(err, gorm.ErrDuplicatedKey):
		wrappedErr := fmt.Errorf("duplicate %s: %w", resource, err)
		span.SetStatus(codes.Error, fmt.Sprintf("duplicate %s", resource))
		r.obs.Logger.Debug(fmt.Sprintf("duplicate %s during %s operation", resource, operation), fields)
		return wrappedErr
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		wrappedErr := fmt.Errorf("context error during %s %s: %w", operation, resource, err)
		span.SetStatus(codes.Error, "Context timeout or cancellation")
		span.RecordError(err, nil)
		r.obs.Logger.Debug(fmt.Sprintf("context error during %s %s operation", operation, resource), fields)
		return wrappedErr
	default:
		wrappedErr := fmt.Errorf("database error during %s %s: %w", operation, resource, err)
		span.SetStatus(codes.Error, "Database error")
		span.RecordError(err, nil)
		r.obs.Logger.Debug(fmt.Sprintf("database error during %s %s operation", operation, resource), fields)
		return wrappedErr
	}
}
