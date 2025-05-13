package repository

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	repo "github.com/dopeCape/merger/internall/ports/repository"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateTask")
	defer span.End()

	if task.Id == "" {
		task.Id = uuid.New().String()
	}

	span.SetAttributes(map[string]string{
		"task_id":  task.Id,
		"queue_id": task.QueueId,
	})

	if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, r.HandleError("task", "create", err, observibility.Field{
			"task_id":  task.Id,
			"queue_id": task.QueueId,
		}, span)
	}

	span.SetStatus(codes.Ok, "Task created")
	r.obs.Logger.Info("created task", observibility.Field{
		"task_id":  task.Id,
		"queue_id": task.QueueId,
	})

	return task, nil
}

func (r *Repository) GetTaskById(ctx context.Context, id string) (*entity.Task, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetTaskById")
	defer span.End()

	span.SetAttributes(map[string]string{"task_id": id})

	var task entity.Task
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error; err != nil {
		return nil, r.HandleError("task", "get", err, observibility.Field{
			"task_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Task found")
	r.obs.Logger.Info("retrieved task", observibility.Field{
		"task_id":  task.Id,
		"queue_id": task.QueueId,
	})

	return &task, nil
}

func (r *Repository) GetTasks(ctx context.Context, filter repo.TaskFilter, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Task], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetTasks")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"page":     strconv.Itoa(opts.Page),
		"limit":    strconv.Itoa(opts.Limit),
		"queue_id": filter.QueueId,
		"is_cron":  strconv.FormatBool(filter.IsCron),
	})

	// Build the query with filters
	baseQuery := r.db.WithContext(ctx).Model(&entity.Task{})

	if filter.QueueId != "" {
		baseQuery = baseQuery.Where("queue_id = ?", filter.QueueId)
	}

	if filter.Status != "" {
		baseQuery = baseQuery.Where("status = ?", filter.Status)
	}

	if filter.Type != "" {
		baseQuery = baseQuery.Where("type = ?", filter.Type)
	}

	if !filter.StartDate.IsZero() {
		baseQuery = baseQuery.Where("updated_at >= ?", filter.StartDate)
	}

	if !filter.EndDate.IsZero() {
		baseQuery = baseQuery.Where("updated_at <= ?", filter.EndDate)
	}

	// For cron tasks
	if filter.IsCron {
		baseQuery = baseQuery.Where("cron_expression != ''")
	}

	// Count total records
	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("tasks", "count", err, observibility.Field{
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Task]{}, err
	}

	// Get paginated tasks
	var tasks []*entity.Task
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&tasks).Error; err != nil {
		err = r.HandleError("tasks", "list", err, observibility.Field{
			"page":   opts.Page,
			"limit":  opts.Limit,
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Task]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Tasks list operation completed")
	r.obs.Logger.Info("retrieved tasks", observibility.Field{
		"page":  opts.Page,
		"limit": opts.Limit,
		"count": len(tasks),
		"total": totalCount,
	})

	return repo.PaginatedResult[*entity.Task]{
		Items:      tasks,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) UpdateTask(ctx context.Context, task *entity.Task) (*entity.Task, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.UpdateTask")
	defer span.End()

	if task.Id == "" {
		return nil, r.HandleError("task", "update", errors.New("task ID cannot be empty"), observibility.Field{}, span)
	}

	span.SetAttributes(map[string]string{
		"task_id": task.Id,
	})

	// Ensure the task exists
	var existingTask entity.Task
	if err := r.db.WithContext(ctx).Where("id = ?", task.Id).First(&existingTask).Error; err != nil {
		return nil, r.HandleError("task", "get", err, observibility.Field{
			"task_id": task.Id,
		}, span)
	}

	// Update the task
	task.UpdatedAt = time.Now()
	if err := r.db.WithContext(ctx).Save(task).Error; err != nil {
		err = r.HandleError("task", "update", err, observibility.Field{
			"task_id": task.Id,
		}, span)
		return nil, err
	}

	span.SetStatus(codes.Ok, "Task updated")
	r.obs.Logger.Info("updated task", observibility.Field{
		"task_id":  task.Id,
		"queue_id": task.QueueId,
		"status":   string(task.Status),
	})

	return task, nil
}

func (r *Repository) DeleteTask(ctx context.Context, id string) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.DeleteTask")
	defer span.End()

	if id == "" {
		return r.HandleError("task", "delete", errors.New("task ID cannot be empty"), observibility.Field{}, span)
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Ensure the task exists
	var task entity.Task
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error; err != nil {
		return r.HandleError("task", "get", err, observibility.Field{
			"task_id": id,
		}, span)
	}

	// Delete the task
	if err := r.db.WithContext(ctx).Delete(&entity.Task{}, "id = ?", id).Error; err != nil {
		return r.HandleError("task", "delete", err, observibility.Field{
			"task_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Task deleted")
	r.obs.Logger.Info("deleted task", obs.Field{
		"task_id": id,
	})

	return nil
}

func (r *Repository) GetTasksByQueueId(ctx context.Context, queueId string, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Task], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetTasksByQueueId")
	defer span.End()

	if queueId == "" {
		return repo.PaginatedResult[*entity.Task]{}, r.HandleError("tasks", "list", errors.New("queue ID cannot be empty"), observibility.Field{}, span)
	}

	filter := repo.TaskFilter{
		QueueId: queueId,
	}

	return r.GetTasks(ctx, filter, opts)
}
