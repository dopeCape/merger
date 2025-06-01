package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	repo "github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) CreateExecution(ctx context.Context, execution *entity.Execution) (*entity.Execution, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateExecution")
	defer span.End()

	span.SetAttributes(map[string]string{
		"execution_id": execution.Id,
		"task_id":      execution.TaskId,
	})

	if err := r.db.WithContext(ctx).Create(execution).Error; err != nil {
		return nil, r.HandleError("execution", "create", err, observibility.Field{
			"execution_id": execution.Id,
			"task_id":      execution.TaskId,
		}, span)
	}

	span.SetStatus(codes.Ok, "Execution created")
	r.obs.Logger.Info("created execution", observibility.Field{
		"execution_id": execution.Id,
		"task_id":      execution.TaskId,
		"status":       string(execution.Status),
	})

	return execution, nil
}

func (r *Repository) GetExecutionById(ctx context.Context, id string) (*entity.Execution, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetExecutionById")
	defer span.End()

	span.SetAttributes(map[string]string{"execution_id": id})

	var execution entity.Execution
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&execution).Error; err != nil {
		return nil, r.HandleError("execution", "get", err, observibility.Field{
			"execution_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Execution found")
	r.obs.Logger.Info("retrieved execution", observibility.Field{
		"execution_id": execution.Id,
		"task_id":      execution.TaskId,
	})

	return &execution, nil
}

func (r *Repository) GetExecutions(ctx context.Context, filter repo.ExecutionFilter, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Execution], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetExecutions")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"page":    strconv.Itoa(opts.Page),
		"limit":   strconv.Itoa(opts.Limit),
		"task_id": filter.TaskId, // Changed from TaskID to TaskId
	})

	// Build the query with filters
	baseQuery := r.db.WithContext(ctx).Model(&entity.Execution{})

	if filter.TaskId != "" { // Changed from TaskID to TaskId
		baseQuery = baseQuery.Where("task_id = ?", filter.TaskId)
	}

	if filter.Status != "" {
		baseQuery = baseQuery.Where("status = ?", filter.Status)
	}

	if !filter.StartDate.IsZero() {
		baseQuery = baseQuery.Where("ran_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		baseQuery = baseQuery.Where("ran_at <= ?", filter.EndDate)
	}

	// Count total records
	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("executions", "count", err, observibility.Field{
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Execution]{}, err
	}

	// Get paginated executions
	var executions []*entity.Execution
	if err := baseQuery.Order("ran_at DESC").Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&executions).Error; err != nil {
		err = r.HandleError("executions", "list", err, observibility.Field{
			"page":   opts.Page,
			"limit":  opts.Limit,
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Execution]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Executions list operation completed")
	r.obs.Logger.Info("retrieved executions", observibility.Field{
		"page":  opts.Page,
		"limit": opts.Limit,
		"count": len(executions),
		"total": totalCount,
	})

	return repo.PaginatedResult[*entity.Execution]{
		Items:      executions,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) UpdateExecution(ctx context.Context, execution *entity.Execution) (*entity.Execution, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.UpdateExecution")
	defer span.End()

	if execution.Id == "" { // Changed from ID to Id
		return nil, r.HandleError("execution", "update", errors.New("execution ID cannot be empty"), observibility.Field{}, span)
	}

	span.SetAttributes(map[string]string{
		"execution_id": execution.Id,     // Changed from ID to Id
		"task_id":      execution.TaskId, // Changed from TaskID to TaskId
	})

	// Ensure the execution exists
	var existingExecution entity.Execution
	if err := r.db.WithContext(ctx).Where("id = ?", execution.Id).First(&existingExecution).Error; err != nil {
		return nil, r.HandleError("execution", "get", err, observibility.Field{
			"execution_id": execution.Id, // Changed from ID to Id
		}, span)
	}

	// Update the execution
	execution.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Save(execution).Error; err != nil {
		err = r.HandleError("execution", "update", err, observibility.Field{
			"execution_id": execution.Id, // Changed from ID to Id
		}, span)
		return nil, err
	}

	span.SetStatus(codes.Ok, "Execution updated")
	r.obs.Logger.Info("updated execution", observibility.Field{
		"execution_id": execution.Id,     // Changed from ID to Id
		"task_id":      execution.TaskId, // Changed from TaskID to TaskId
		"status":       string(execution.Status),
	})

	return execution, nil
}

func (r *Repository) GetExecutionsByTaskId(ctx context.Context, taskId string, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Execution], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetExecutionsByTaskId")
	defer span.End()

	if taskId == "" {
		return repo.PaginatedResult[*entity.Execution]{}, r.HandleError("executions", "list", errors.New("task ID cannot be empty"), observibility.Field{}, span)
	}

	filter := repo.ExecutionFilter{
		TaskId: taskId, // Changed from TaskID to TaskId
	}

	return r.GetExecutions(ctx, filter, opts)
}
