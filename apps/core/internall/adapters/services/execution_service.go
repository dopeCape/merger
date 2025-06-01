package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	app_errors "github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
)

type ExecutionService struct {
	obs  *obs.Observibility
	repo repository.Repository
}

func NewExecutionService(obs *observibility.Observibility, repo repository.Repository) *ExecutionService {
	return &ExecutionService{
		obs:  obs,
		repo: repo,
	}
}

func (s *ExecutionService) GetExecutionById(ctx context.Context, id string) (*entity.Execution, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ExecutionService.GetExecutionById")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("execution ID cannot be empty"), "Invalid input: missing execution ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"execution_id": id,
	})

	s.obs.Logger.Debug("Getting execution by ID", obs.Field{
		"execution_id": id,
	})

	execution, err := s.repo.GetExecutionById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get execution from database: %w", err),
			"Failed to get execution", obs.Field{
				"execution_id": id,
			})
	}

	if execution == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("execution not found"), "Execution not found", obs.Field{
			"execution_id": id,
		})
	}

	span.SetStatus(codes.Ok, "Execution retrieved successfully")
	s.obs.Logger.Info("Retrieved execution", obs.Field{
		"execution_id": execution.Id,     // Changed from ID to Id
		"task_id":      execution.TaskId, // Changed from TaskID to TaskId
	})

	return execution, nil
}

func (s *ExecutionService) GetExecutionsByTaskId(ctx context.Context, taskId string, page, limit int) (repository.PaginatedResult[*entity.Execution], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ExecutionService.GetExecutionsByTaskId")
	defer span.End()

	if taskId == "" {
		return repository.PaginatedResult[*entity.Execution]{}, s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": taskId,
		"page":    fmt.Sprintf("%d", page),
		"limit":   fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting executions by task ID", obs.Field{
		"task_id": taskId,
		"page":    page,
		"limit":   limit,
	})

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetExecutionsByTaskId(ctx, taskId, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Execution]{}, s.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("Failed to get executions from database: %w", err),
			"Failed to get executions for task", obs.Field{
				"task_id": taskId,
			})
	}

	span.SetStatus(codes.Ok, "Executions retrieved successfully")
	s.obs.Logger.Info("Retrieved executions for task", obs.Field{
		"task_id": taskId,
		"count":   result.TotalCount,
	})

	return result, nil
}

func (s *ExecutionService) GetExecutions(ctx context.Context, status entity.Status, startDate, endDate time.Time, page, limit int) (repository.PaginatedResult[*entity.Execution], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ExecutionService.GetExecutions")
	defer span.End()

	span.SetAttributes(map[string]string{
		"status": string(status),
		"page":   fmt.Sprintf("%d", page),
		"limit":  fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting executions with filter", obs.Field{
		"status": string(status),
		"page":   page,
		"limit":  limit,
	})

	filter := repository.ExecutionFilter{
		Status:    status,
		StartDate: startDate,
		EndDate:   endDate,
	}

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetExecutions(ctx, filter, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Execution]{}, s.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("Failed to get executions from database: %w", err),
			"Failed to get executions", obs.Field{
				"status": string(status),
			})
	}

	span.SetStatus(codes.Ok, "Executions retrieved successfully")
	s.obs.Logger.Info("Retrieved executions", obs.Field{
		"count": result.TotalCount,
	})

	return result, nil
}

func (s *ExecutionService) GetRecentExecutions(ctx context.Context, page, limit int) (repository.PaginatedResult[*entity.Execution], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ExecutionService.GetRecentExecutions")
	defer span.End()

	span.SetAttributes(map[string]string{
		"page":  fmt.Sprintf("%d", page),
		"limit": fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting recent executions", obs.Field{
		"page":  page,
		"limit": limit,
	})

	// Get executions from the last 24 hours
	endDate := time.Now()
	startDate := endDate.Add(-24 * time.Hour)

	filter := repository.ExecutionFilter{
		StartDate: startDate,
		EndDate:   endDate,
	}

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetExecutions(ctx, filter, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Execution]{}, s.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("Failed to get recent executions from database: %w", err),
			"Failed to get recent executions", obs.Field{})
	}

	span.SetStatus(codes.Ok, "Recent executions retrieved successfully")
	s.obs.Logger.Info("Retrieved recent executions", obs.Field{
		"count": result.TotalCount,
	})

	return result, nil
}

func (s *ExecutionService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
