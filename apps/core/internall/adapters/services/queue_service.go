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

type QueueService struct {
	obs          *obs.Observibility
	repo         repository.Repository
	queueManager queue_manager.QueueManager
}

func NewQueueService(obs *observibility.Observibility, repo repository.Repository, queueManager queue_manager.QueueManager) *QueueService {
	return &QueueService{
		obs:          obs,
		repo:         repo,
		queueManager: queueManager,
	}
}

type CreateQueueInput struct {
	Name          string `json:"name" validate:"required"`
	Priority      int    `json:"priority"`
	Concurrency   int    `json:"concurrency"`
	EnvironmentId string `json:"environment_id" validate:"required"`
}

type UpdateQueueInput struct {
	Name        *string `json:"name"`
	Priority    *int    `json:"priority"`
	Concurrency *int    `json:"concurrency"`
	Id          string  `json:"id" validate:"required"`
}

func (s *QueueService) GetQueueById(ctx context.Context, id string) (*entity.Queue, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "QueueService.GetQueueById")
	defer span.End()

	if id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"queue_id": id,
	})

	s.obs.Logger.Debug("Getting queue by ID", obs.Field{
		"queue_id": id,
	})

	queue, err := s.repo.GetQueueById(ctx, id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get queue from database: %w", err),
			"Failed to get queue", obs.Field{
				"queue_id": id,
			})
	}

	if queue == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("queue not found"), "Queue not found", obs.Field{
			"queue_id": id,
		})
	}

	span.SetStatus(codes.Ok, "Queue retrieved successfully")
	s.obs.Logger.Info("Retrieved queue", obs.Field{
		"queue_id": queue.Id,
		"name":     queue.Name,
	})

	return queue, nil
}

func (s *QueueService) GetQueuesByEnvironmentId(ctx context.Context, environmentId string, page, limit int) (repository.PaginatedResult[*entity.Queue], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "QueueService.GetQueuesByEnvironmentId")
	defer span.End()

	if environmentId == "" {
		return repository.PaginatedResult[*entity.Queue]{}, s.handleError(span, app_errors.BadRequest, errors.New("environment ID cannot be empty"), "Invalid input: missing environment ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"environment_id": environmentId,
		"page":           fmt.Sprintf("%d", page),
		"limit":          fmt.Sprintf("%d", limit),
	})

	s.obs.Logger.Debug("Getting queues by environment ID", obs.Field{
		"environment_id": environmentId,
		"page":           page,
		"limit":          limit,
	})

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := s.repo.GetQueuesByEnvironmentId(ctx, environmentId, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Queue]{}, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get queues from database: %w", err),
			"Failed to get queues for environment", obs.Field{
				"environment_id": environmentId,
				"page":           page,
				"limit":          limit,
			})
	}

	span.SetStatus(codes.Ok, "Queues retrieved successfully")
	s.obs.Logger.Info("Retrieved queues for environment", obs.Field{
		"environment_id": environmentId,
		"count":          result.TotalCount,
		"page":           result.Page,
		"limit":          result.Limit,
	})

	return result, nil
}

func (s *QueueService) CreateQueue(ctx context.Context, input CreateQueueInput) (*entity.Queue, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "QueueService.CreateQueue")
	defer span.End()

	if input.Name == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("queue name cannot be empty"), "Invalid input: missing queue name", obs.Field{})
	}

	if input.EnvironmentId == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("environment ID cannot be empty"), "Invalid input: missing environment ID", obs.Field{})
	}

	if input.Priority <= 0 {
		input.Priority = 0
	}

	if input.Concurrency <= 0 {
		input.Concurrency = 5
	}

	span.SetAttributes(map[string]string{
		"name":           input.Name,
		"environment_id": input.EnvironmentId,
		"priority":       fmt.Sprintf("%d", input.Priority),
		"concurrency":    fmt.Sprintf("%d", input.Concurrency),
	})

	s.obs.Logger.Debug("Creating queue", obs.Field{
		"name":           input.Name,
		"environment_id": input.EnvironmentId,
		"priority":       input.Priority,
		"concurrency":    input.Concurrency,
	})

	// Create queue entity
	queue := &entity.Queue{
		Id:            uuid.New().String(),
		Name:          input.Name,
		Priority:      input.Priority,
		Concurrency:   input.Concurrency,
		EnvironmentId: input.EnvironmentId,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Create in database
	createdQueue, err := s.repo.CreateQueue(ctx, queue)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to create queue in database: %w", err),
			"Failed to create queue", obs.Field{
				"name":           input.Name,
				"environment_id": input.EnvironmentId,
			})
	}

	// Register with queue manager
	qmErr := s.queueManager.Create(ctx, createdQueue)
	if qmErr != nil {
		// If the queue manager fails, we still have the database record.
		// Log the error but return the created queue
		span.RecordError(qmErr, nil)
		s.obs.Logger.Error("Failed to register queue with queue manager", obs.Field{
			"queue_id":       createdQueue.Id,
			"name":           createdQueue.Name,
			"environment_id": createdQueue.EnvironmentId,
			"error":          qmErr.Error(),
		})
	}

	span.SetStatus(codes.Ok, "Queue created successfully")
	s.obs.Logger.Info("Created queue", obs.Field{
		"queue_id":       createdQueue.Id,
		"name":           createdQueue.Name,
		"environment_id": createdQueue.EnvironmentId,
	})

	return createdQueue, nil
}

func (s *QueueService) UpdateQueue(ctx context.Context, input UpdateQueueInput) (*entity.Queue, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "QueueService.UpdateQueue")
	defer span.End()

	if input.Id == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"queue_id": input.Id,
	})

	// Get existing queue
	existingQueue, err := s.repo.GetQueueById(ctx, input.Id)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get queue from database: %w", err),
			"Failed to get queue for update", obs.Field{
				"queue_id": input.Id,
			})
	}

	if existingQueue == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("queue not found"), "Queue not found", obs.Field{
			"queue_id": input.Id,
		})
	}

	// Create updated queue entity
	updatedQueue := &entity.Queue{
		Id:            existingQueue.Id,
		Name:          existingQueue.Name,
		Priority:      existingQueue.Priority,
		Concurrency:   existingQueue.Concurrency,
		EnvironmentId: existingQueue.EnvironmentId,
		UpdatedAt:     time.Now(),
	}

	// Apply updates if provided
	if input.Name != nil {
		updatedQueue.Name = *input.Name
	}

	if input.Priority != nil {
		updatedQueue.Priority = *input.Priority
	}

	if input.Concurrency != nil {
		updatedQueue.Concurrency = *input.Concurrency
	}

	s.obs.Logger.Debug("Updating queue", obs.Field{
		"queue_id":    updatedQueue.Id,
		"name":        updatedQueue.Name,
		"priority":    updatedQueue.Priority,
		"concurrency": updatedQueue.Concurrency,
	})

	// Update in database
	result, err := s.repo.UpdateQueue(ctx, updatedQueue)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to update queue in database: %w", err),
			"Failed to update queue", obs.Field{
				"queue_id": input.Id,
			})
	}

	// Update in queue manager
	qmErr := s.queueManager.Update(ctx, result)
	if qmErr != nil {
		// If the queue manager fails, we still have the database update.
		// Log the error but return the updated queue
		span.RecordError(qmErr, nil)
		s.obs.Logger.Error("Failed to update queue in queue manager", obs.Field{
			"queue_id": result.Id,
			"name":     result.Name,
			"error":    qmErr.Error(),
		})
	}

	span.SetStatus(codes.Ok, "Queue updated successfully")
	s.obs.Logger.Info("Updated queue", obs.Field{
		"queue_id":    result.Id,
		"name":        result.Name,
		"concurrency": result.Concurrency,
	})

	return result, nil
}

func (s *QueueService) DeleteQueue(ctx context.Context, id string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "QueueService.DeleteQueue")
	defer span.End()

	if id == "" {
		return s.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"queue_id": id,
	})

	// Get existing queue
	existingQueue, err := s.repo.GetQueueById(ctx, id)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get queue from database: %w", err),
			"Failed to get queue for deletion", obs.Field{
				"queue_id": id,
			})
	}

	if existingQueue == nil {
		return s.handleError(span, app_errors.NotFound, errors.New("queue not found"), "Queue not found", obs.Field{
			"queue_id": id,
		})
	}

	s.obs.Logger.Debug("Deleting queue", obs.Field{
		"queue_id": id,
		"name":     existingQueue.Name,
	})

	// Delete from queue manager first
	qmErr := s.queueManager.Delete(ctx, existingQueue)
	if qmErr != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to delete queue from queue manager: %w", qmErr),
			"Failed to delete queue from queue manager", obs.Field{
				"queue_id": id,
				"name":     existingQueue.Name,
			})
	}

	// Delete from database
	if err := s.repo.DeleteQueue(ctx, id); err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to delete queue from database: %w", err),
			"Failed to delete queue from database", obs.Field{
				"queue_id": id,
				"name":     existingQueue.Name,
			})
	}

	span.SetStatus(codes.Ok, "Queue deleted successfully")
	s.obs.Logger.Info("Deleted queue", obs.Field{
		"queue_id": id,
		"name":     existingQueue.Name,
	})

	return nil
}

func (s *QueueService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
