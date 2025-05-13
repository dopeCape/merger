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
	queue_manager "github.com/dopeCape/merger/internall/ports/queue"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
)

type TaskService struct {
	obs          *obs.Observibility
	repo         repository.Repository
	queueManager queue_manager.QueueManager
}

func NewTaskService(obs *observibility.Observibility, repo repository.Repository, queueManager queue_manager.QueueManager) *TaskService {
	return &TaskService{
		obs:          obs,
		repo:         repo,
		queueManager: queueManager,
	}
}

type CreateTaskInput struct {
	Name           string                `json:"name" validate:"required"`
	URL            string                `json:"url" validate:"required,url"`
	QueueId        string                `json:"queue_id" validate:"required"`
	Payload        string                `json:"payload"`
	Headers        []string              `json:"headers"`
	MaxRetries     int                   `json:"max_retries"`
	Timeout        int                   `json:"timeout"`
	Type           entity.TaskType       `json:"type"`
	ScheduledAt    *time.Time            `json:"scheduled_at"`
	DelaySeconds   int                   `json:"delay_seconds"`
	CronExpression string                `json:"cron_expression" validate:"omitempty,cron"`
	WebhookURL     string                `json:"webhook_url" validate:"omitempty,url"`
	Webhook        entity.WebhookTrigger `json:"webhook_trigger"`
}

type UpdateTaskInput struct {
	Name           *string                `json:"name"`
	URL            *string                `json:"url" validate:"omitempty,url"`
	QueueId        *string                `json:"queue_id"`
	Payload        *string                `json:"payload"`
	Headers        *[]string              `json:"headers"`
	MaxRetries     *int                   `json:"max_retries"`
	Timeout        *int                   `json:"timeout"`
	Status         *entity.Status         `json:"status"`
	CronExpression *string                `json:"cron_expression" validate:"omitempty,cron"`
	WebhookURL     *string                `json:"webhook_url" validate:"omitempty,url"`
	Webhook        *entity.WebhookTrigger `json:"webhook_trigger"`
}

func (s *TaskService) CreateTask(ctx context.Context, input CreateTaskInput) (*entity.Task, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.CreateTask")
	defer span.End()

	if input.Name == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task name cannot be empty"), "Invalid input: missing task name", obs.Field{})
	}

	if input.URL == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("URL cannot be empty"), "Invalid input: missing URL", obs.Field{})
	}

	if input.QueueId == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{})
	}

	// Set default values
	if input.MaxRetries <= 0 {
		input.MaxRetries = 3
	}

	if input.Timeout <= 0 {
		input.Timeout = 30 // Default timeout in seconds
	}

	// Create task entity
	task := &entity.Task{
		Id:             uuid.New().String(),
		Name:           input.Name,
		URL:            input.URL,
		QueueId:        input.QueueId,
		Payload:        input.Payload,
		Headers:        input.Headers,
		MaxRetries:     input.MaxRetries,
		Timeout:        input.Timeout,
		Type:           input.Type,
		Status:         entity.Pending,
		UpdatedAt:      time.Now(),
		CronExpression: input.CronExpression,
		WebhookURL:     input.WebhookURL,
		Webhook:        input.Webhook,
	}

	// Handle scheduled time if provided
	if input.ScheduledAt != nil && !input.ScheduledAt.IsZero() {
		task.ScheduledAt = *input.ScheduledAt
		task.Type = entity.Schedule
	} else if input.DelaySeconds > 0 {
		task.Delayed = time.Now().Add(time.Duration(input.DelaySeconds) * time.Second)
		task.Type = entity.Delay
	} else if input.CronExpression != "" {
		task.Type = entity.Cron
	} else {
		task.Type = entity.Instant
	}

	span.SetAttributes(map[string]string{
		"task_name": task.Name,
		"queue_id":  task.QueueId,
		"type":      string(task.Type),
	})

	s.obs.Logger.Debug("Creating task", obs.Field{
		"task_name": task.Name,
		"queue_id":  task.QueueId,
		"type":      string(task.Type),
	})

	// Save to repository first
	createdTask, err := s.repo.CreateTask(ctx, task)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to create task in database: %w", err),
			"Failed to create task", obs.Field{
				"task_name": task.Name,
				"queue_id":  task.QueueId,
			})
	}

	// Based on type, enqueue the task appropriately
	var internalId string
	var enqueueErr error

	switch task.Type {
	case entity.Schedule:
		internalId, enqueueErr = s.queueManager.EnqueueAt(ctx, createdTask)
	case entity.Delay:
		internalId, enqueueErr = s.queueManager.EnqueueWithDelay(ctx, createdTask)
	case entity.Instant:
		internalId, enqueueErr = s.queueManager.Enqueue(ctx, createdTask)
	case entity.Cron:
		internalId = ""
		enqueueErr = nil
	}

	if enqueueErr != nil {
		// If enqueue fails, update the task with error status
		createdTask.Status = entity.Failed
		createdTask.LastErr = enqueueErr.Error()
		createdTask.LastErrAt = time.Now()

		_, updateErr := s.repo.UpdateTask(ctx, createdTask)
		if updateErr != nil {
			s.obs.Logger.Error("Failed to update task status after enqueue failure", obs.Field{
				"task_id": createdTask.Id,
				"error":   updateErr.Error(),
			})
		}

		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to enqueue task: %w", enqueueErr),
			"Failed to enqueue task", obs.Field{
				"task_id":  createdTask.Id,
				"queue_id": createdTask.QueueId,
			})
	}

	// If enqueue succeeded and an internal ID was generated, update the task
	if internalId != "" {
		createdTask.InternalId = internalId
		createdTask, err = s.repo.UpdateTask(ctx, createdTask)
		if err != nil {
			s.obs.Logger.Error("Failed to update task with internal ID", obs.Field{
				"task_id":     createdTask.Id,
				"internal_id": internalId,
				"error":       err.Error(),
			})
		}
	}

	span.SetStatus(codes.Ok, "Task created successfully")
	s.obs.Logger.Info("Created task", obs.Field{
		"task_id":  createdTask.Id,
		"name":     createdTask.Name,
		"queue_id": createdTask.QueueId,
		"type":     string(createdTask.Type),
	})

	return createdTask, nil
}

func (s *TaskService) GetTaskById(ctx context.Context, id string) (*entity.Task, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.GetTaskById")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	s.obs.Logger.Debug("Getting task by ID", obs.Field{
		"task_id": id,
	})

	task, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get task from database: %w", err),
			"Failed to get task", obs.Field{
				"task_id": id,
			})
	}

	if task == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("task not found"), "Task not found", obs.Field{
			"task_id": id,
		})
	}

	span.SetStatus(codes.Ok, "Task retrieved successfully")
	s.obs.Logger.Info("Retrieved task", obs.Field{
		"task_id":  task.Id,
		"name":     task.Name,
		"queue_id": task.QueueId,
	})

	return task, nil
}

func (s *TaskService) GetTasks(ctx context.Context, queueId string, status entity.Status, isCron bool, page, limit int) (repository.PaginatedResult[*entity.Task], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.GetTasks")
	defer span.End()

	span.SetAttributes(map[string]string{
		"queue_id": queueId,
		"status":   string(status),
		"is_cron":  fmt.Sprintf("%t", isCron),
		"page":     fmt.Sprintf("%d", page),
		"limit":    fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting tasks with filter", obs.Field{
		"queue_id": queueId,
		"status":   string(status),
		"is_cron":  isCron,
		"page":     page,
		"limit":    limit,
	})

	filter := repository.TaskFilter{
		QueueId: queueId,
		Status:  status,
		IsCron:  isCron,
	}

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetTasks(ctx, filter, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Task]{}, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get tasks from database: %w", err),
			"Failed to get tasks", obs.Field{
				"queue_id": queueId,
				"status":   string(status),
				"is_cron":  isCron,
			})
	}

	span.SetStatus(codes.Ok, "Tasks retrieved successfully")
	s.obs.Logger.Info("Retrieved tasks", obs.Field{
		"count": result.TotalCount,
		"page":  result.Page,
		"limit": result.Limit,
	})

	return result, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, input UpdateTaskInput) (*entity.Task, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.UpdateTask")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Get existing task
	existingTask, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get task from database: %w", err),
			"Failed to get task for update", obs.Field{
				"task_id": id,
			})
	}

	if existingTask == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("task not found"), "Task not found", obs.Field{
			"task_id": id,
		})
	}

	s.obs.Logger.Debug("Updating task", obs.Field{
		"task_id": id,
	})

	// Apply updates if provided
	if input.Name != nil {
		existingTask.Name = *input.Name
	}

	if input.URL != nil {
		existingTask.URL = *input.URL
	}

	if input.QueueId != nil {
		existingTask.QueueId = *input.QueueId
	}

	if input.Payload != nil {
		existingTask.Payload = *input.Payload
	}

	if input.Headers != nil {
		existingTask.Headers = *input.Headers
	}

	if input.MaxRetries != nil {
		existingTask.MaxRetries = *input.MaxRetries
	}

	if input.Timeout != nil {
		existingTask.Timeout = *input.Timeout
	}

	if input.Status != nil {
		existingTask.Status = *input.Status
	}

	if input.CronExpression != nil {
		existingTask.CronExpression = *input.CronExpression
	}

	if input.WebhookURL != nil {
		existingTask.WebhookURL = *input.WebhookURL
	}

	if input.Webhook != nil {
		existingTask.Webhook = *input.Webhook
	}

	existingTask.UpdatedAt = time.Now()

	// If the task has an internal ID, we need to update it in the queue manager
	needsQueueUpdate := existingTask.InternalId != "" &&
		(input.URL != nil || input.Payload != nil || input.Headers != nil ||
			input.MaxRetries != nil || input.Timeout != nil || input.QueueId != nil)

	if needsQueueUpdate {
		// Update the task in the queue manager
		if err := s.queueManager.UpdateTask(ctx, existingTask); err != nil {
			return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to update task in queue manager: %w", err),
				"Failed to update task in queue manager", obs.Field{
					"task_id": id,
				})
		}
	}

	// Update in database
	updatedTask, err := s.repo.UpdateTask(ctx, existingTask)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to update task in database: %w", err),
			"Failed to update task", obs.Field{
				"task_id": id,
			})
	}

	span.SetStatus(codes.Ok, "Task updated successfully")
	s.obs.Logger.Info("Updated task", obs.Field{
		"task_id":  updatedTask.Id,
		"name":     updatedTask.Name,
		"queue_id": updatedTask.QueueId,
		"status":   string(updatedTask.Status),
	})

	return updatedTask, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.DeleteTask")
	defer span.End()

	if id == "" {
		return s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Get existing task
	existingTask, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get task from database: %w", err),
			"Failed to get task for deletion", obs.Field{
				"task_id": id,
			})
	}

	if existingTask == nil {
		return s.handleError(span, app_errors.NotFound, errors.New("task not found"), "Task not found", obs.Field{
			"task_id": id,
		})
	}

	s.obs.Logger.Debug("Deleting task", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	if existingTask.InternalId != "" {
		dequeueErr := s.queueManager.Dequeue(ctx, existingTask.InternalId, existingTask.QueueId)
		if dequeueErr != nil {
			s.obs.Logger.Error("Failed to dequeue task", obs.Field{
				"task_id":     id,
				"internal_id": existingTask.InternalId,
				"error":       dequeueErr.Error(),
			})
		}
	}

	// Delete from database
	if err := s.repo.DeleteTask(ctx, id); err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to delete task from database: %w", err),
			"Failed to delete task", obs.Field{
				"task_id": id,
				"name":    existingTask.Name,
			})
	}

	span.SetStatus(codes.Ok, "Task deleted successfully")
	s.obs.Logger.Info("Deleted task", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	return nil
}

func (s *TaskService) RunTaskNow(ctx context.Context, id string) (*entity.Task, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.RunTaskNow")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Get existing task
	existingTask, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get task from database: %w", err),
			"Failed to get task for immediate execution", obs.Field{
				"task_id": id,
			})
	}

	if existingTask == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("task not found"), "Task not found", obs.Field{
			"task_id": id,
		})
	}

	s.obs.Logger.Debug("Running task now", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	// Run the task
	runErr := s.queueManager.RunNow(ctx, existingTask)
	if runErr != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to run task immediately: %w", runErr),
			"Failed to run task immediately", obs.Field{
				"task_id": id,
				"name":    existingTask.Name,
			})
	}

	// Update the task status
	existingTask.Status = entity.Pending
	existingTask.UpdatedAt = time.Now()

	updatedTask, err := s.repo.UpdateTask(ctx, existingTask)
	if err != nil {
		s.obs.Logger.Error("Failed to update task status after running", obs.Field{
			"task_id": id,
			"error":   err.Error(),
		})
	}

	span.SetStatus(codes.Ok, "Task scheduled for immediate execution")
	s.obs.Logger.Info("Task scheduled for immediate execution", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	return updatedTask, nil
}

func (s *TaskService) GetCronTasks(ctx context.Context, page, limit int) (repository.PaginatedResult[*entity.Task], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.GetCronTasks")
	defer span.End()

	span.SetAttributes(map[string]string{
		"page":  fmt.Sprintf("%d", page),
		"limit": fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting cron tasks", obs.Field{
		"page":  page,
		"limit": limit,
	})

	filter := repository.TaskFilter{
		IsCron: true,
	}

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetTasks(ctx, filter, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Task]{}, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get cron tasks from database: %w", err),
			"Failed to get cron tasks", obs.Field{})
	}

	span.SetStatus(codes.Ok, "Cron tasks retrieved successfully")
	s.obs.Logger.Info("Retrieved cron tasks", obs.Field{
		"count": result.TotalCount,
		"page":  result.Page,
		"limit": result.Limit,
	})

	return result, nil
}

func (s *TaskService) UpdateCronTask(ctx context.Context, id string, input UpdateTaskInput) (*entity.Task, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.UpdateCronTask")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Get existing task
	existingTask, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get cron task from database: %w", err),
			"Failed to get cron task for update", obs.Field{
				"task_id": id,
			})
	}

	if existingTask == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("cron task not found"), "Cron task not found", obs.Field{
			"task_id": id,
		})
	}

	// Verify it's a cron task
	if existingTask.CronExpression == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("task is not a cron task"), "Task is not a cron task", obs.Field{
			"task_id": id,
		})
	}

	s.obs.Logger.Debug("Updating cron task", obs.Field{
		"task_id": id,
	})

	// Apply updates if provided
	if input.Name != nil {
		existingTask.Name = *input.Name
	}

	if input.URL != nil {
		existingTask.URL = *input.URL
	}

	if input.QueueId != nil {
		existingTask.QueueId = *input.QueueId
	}

	if input.Payload != nil {
		existingTask.Payload = *input.Payload
	}

	if input.Headers != nil {
		existingTask.Headers = *input.Headers
	}

	if input.MaxRetries != nil {
		existingTask.MaxRetries = *input.MaxRetries
	}

	if input.Timeout != nil {
		existingTask.Timeout = *input.Timeout
	}

	if input.Status != nil {
		existingTask.Status = *input.Status
	}

	if input.CronExpression != nil {
		existingTask.CronExpression = *input.CronExpression
	}

	if input.WebhookURL != nil {
		existingTask.WebhookURL = *input.WebhookURL
	}

	if input.Webhook != nil {
		existingTask.Webhook = *input.Webhook
	}

	existingTask.UpdatedAt = time.Now()

	// Update in database
	updatedTask, err := s.repo.UpdateTask(ctx, existingTask)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to update cron task in database: %w", err),
			"Failed to update cron task", obs.Field{
				"task_id": id,
			})
	}

	span.SetStatus(codes.Ok, "Cron task updated successfully")
	s.obs.Logger.Info("Updated cron task", obs.Field{
		"task_id":         updatedTask.Id,
		"name":            updatedTask.Name,
		"cron_expression": updatedTask.CronExpression,
	})

	return updatedTask, nil
}

func (s *TaskService) DeleteCronTask(ctx context.Context, id string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "TaskService.DeleteCronTask")
	defer span.End()

	if id == "" {
		return s.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": id,
	})

	// Get existing task
	existingTask, err := s.repo.GetTaskById(ctx, id)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get cron task from database: %w", err),
			"Failed to get cron task for deletion", obs.Field{
				"task_id": id,
			})
	}

	if existingTask == nil {
		return s.handleError(span, app_errors.NotFound, errors.New("cron task not found"), "Cron task not found", obs.Field{
			"task_id": id,
		})
	}

	// Verify it's a cron task
	if existingTask.CronExpression == "" {
		return s.handleError(span, app_errors.BadRequest, errors.New("task is not a cron task"), "Task is not a cron task", obs.Field{
			"task_id": id,
		})
	}

	s.obs.Logger.Debug("Deleting cron task", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	// Delete from database
	if err := s.repo.DeleteTask(ctx, id); err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to delete cron task from database: %w", err),
			"Failed to delete cron task", obs.Field{
				"task_id": id,
				"name":    existingTask.Name,
			})
	}

	span.SetStatus(codes.Ok, "Cron task deleted successfully")
	s.obs.Logger.Info("Deleted cron task", obs.Field{
		"task_id": id,
		"name":    existingTask.Name,
	})

	return nil
}

func (s *TaskService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
