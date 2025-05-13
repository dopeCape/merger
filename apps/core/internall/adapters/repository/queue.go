package repository

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	repo "github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) GetQueueById(ctx context.Context, id string) (*entity.Queue, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetQueueById")
	defer span.End()
	span.SetAttributes(map[string]string{"queue_id": id})

	var queue entity.Queue
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&queue).Error; err != nil {
		return nil, r.HandleError("queue", "get", err, observibility.Field{
			"queue_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Queue found")
	r.obs.Logger.Info("retrieved queue", observibility.Field{
		"queue_id": queue.Id,
		"name":     queue.Name,
	})
	return &queue, nil
}

func (r *Repository) GetQueuesByEnvironmentId(ctx context.Context, environmentId string, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Queue], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetQueuesByEnvironmentId")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"environment_id": environmentId,
		"page":           strconv.Itoa(opts.Page),
		"limit":          strconv.Itoa(opts.Limit),
	})

	baseQuery := r.db.WithContext(ctx).Model(&entity.Queue{}).Where("environment_id = ?", environmentId)

	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("queues", "count", err, observibility.Field{
			"environment_id": environmentId,
		}, span)
		return repo.PaginatedResult[*entity.Queue]{}, err
	}

	var queues []*entity.Queue
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&queues).Error; err != nil {
		err = r.HandleError("queues", "list", err, observibility.Field{
			"environment_id": environmentId,
			"page":           opts.Page,
			"limit":          opts.Limit,
		}, span)
		return repo.PaginatedResult[*entity.Queue]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Queues list operation completed")
	r.obs.Logger.Info("retrieved queues", observibility.Field{
		"environment_id": environmentId,
		"page":           opts.Page,
		"limit":          opts.Limit,
		"count":          len(queues),
		"total":          totalCount,
	})

	return repo.PaginatedResult[*entity.Queue]{
		Items:      queues,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) GetQueues(ctx context.Context, filter repo.QueueFilter, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Queue], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetQueues")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"page":               strconv.Itoa(opts.Page),
		"limit":              strconv.Itoa(opts.Limit),
		"has_name_filter":    strconv.FormatBool(filter.Name != ""),
		"has_environment_id": strconv.FormatBool(filter.EnvironmentId != ""),
	})

	baseQuery := r.db.WithContext(ctx).Model(&entity.Queue{})

	// Apply filters
	if filter.Name != "" {
		baseQuery = baseQuery.Where("name LIKE ?", "%"+filter.Name+"%")
	}
	if filter.EnvironmentId != "" {
		baseQuery = baseQuery.Where("environment_id = ?", filter.EnvironmentId)
	}

	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("queues", "count", err, observibility.Field{
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Queue]{}, err
	}

	var queues []*entity.Queue
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&queues).Error; err != nil {
		err = r.HandleError("queues", "list", err, observibility.Field{
			"page":   opts.Page,
			"limit":  opts.Limit,
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.Queue]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Queues list operation completed")
	r.obs.Logger.Info("retrieved queues", observibility.Field{
		"page":  opts.Page,
		"limit": opts.Limit,
		"count": len(queues),
		"total": totalCount,
	})

	return repo.PaginatedResult[*entity.Queue]{
		Items:      queues,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) CreateQueue(ctx context.Context, queue *entity.Queue) (*entity.Queue, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateQueue")
	defer span.End()

	if queue.Id == "" || queue.Name == "" || queue.EnvironmentId == "" {
		return nil, r.HandleError("queue", "create", errors.New("invalid queue data"), observibility.Field{
			"queue": queue,
		}, span)
	}

	span.SetAttributes(map[string]string{
		"queue_id":       queue.Id,
		"name":           queue.Name,
		"environment_id": queue.EnvironmentId,
	})

	if err := r.db.WithContext(ctx).Create(queue).Error; err != nil {
		err = r.HandleError("queue", "create", err, observibility.Field{
			"queue_id":       queue.Id,
			"name":           queue.Name,
			"environment_id": queue.EnvironmentId,
		}, span)
		return nil, err
	}

	span.SetStatus(codes.Ok, "Queue created")
	r.obs.Logger.Info("created queue", observibility.Field{
		"queue_id":       queue.Id,
		"name":           queue.Name,
		"environment_id": queue.EnvironmentId,
	})

	return queue, nil
}

func (r *Repository) UpdateQueue(ctx context.Context, queue *entity.Queue) (*entity.Queue, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.UpdateQueue")
	defer span.End()

	if queue.Id == "" {
		return nil, r.HandleError("queue", "update", errors.New("queue ID cannot be empty"), observibility.Field{}, span)
	}

	span.SetAttributes(map[string]string{
		"queue_id": queue.Id,
		"name":     queue.Name,
	})

	// Get current queue to verify it exists
	var existingQueue entity.Queue
	if err := r.db.WithContext(ctx).Where("id = ?", queue.Id).First(&existingQueue).Error; err != nil {
		return nil, r.HandleError("queue", "get", err, observibility.Field{
			"queue_id": queue.Id,
		}, span)
	}

	// Update only non-zero/empty fields
	updates := map[string]interface{}{}
	if queue.Name != "" {
		updates["name"] = queue.Name
	}
	if queue.Priority != 0 {
		updates["priority"] = queue.Priority
	}
	if queue.Concurrency != 0 {
		updates["concurrency"] = queue.Concurrency
	}
	updates["updated_at"] = queue.UpdatedAt

	if err := r.db.WithContext(ctx).Model(&entity.Queue{}).Where("id = ?", queue.Id).Updates(updates).Error; err != nil {
		err = r.HandleError("queue", "update", err, observibility.Field{
			"queue_id": queue.Id,
		}, span)
		return nil, err
	}

	// Get the updated queue
	var updatedQueue entity.Queue
	if err := r.db.WithContext(ctx).Where("id = ?", queue.Id).First(&updatedQueue).Error; err != nil {
		err = r.HandleError("queue", "get", err, observibility.Field{
			"queue_id": queue.Id,
		}, span)
		return nil, err
	}

	span.SetStatus(codes.Ok, "Queue updated")
	r.obs.Logger.Info("updated queue", observibility.Field{
		"queue_id": updatedQueue.Id,
		"name":     updatedQueue.Name,
	})

	return &updatedQueue, nil
}

func (r *Repository) DeleteQueue(ctx context.Context, id string) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.DeleteQueue")
	defer span.End()

	if id == "" {
		return r.HandleError("queue", "delete", errors.New("queue ID cannot be empty"), observibility.Field{}, span)
	}

	span.SetAttributes(map[string]string{
		"queue_id": id,
	})

	// Get the queue to verify it exists
	var queue entity.Queue
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&queue).Error; err != nil {
		return r.HandleError("queue", "get", err, observibility.Field{
			"queue_id": id,
		}, span)
	}

	// Delete the queue
	if err := r.db.WithContext(ctx).Delete(&entity.Queue{}, "id = ?", id).Error; err != nil {
		return r.HandleError("queue", "delete", err, observibility.Field{
			"queue_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Queue deleted")
	r.obs.Logger.Info("deleted queue", obs.Field{
		"queue_id": id,
		"name":     queue.Name,
	})

	return nil
}
