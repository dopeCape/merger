package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	app_errors "github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	queue_manager "github.com/dopeCape/merger/internall/ports/queue"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/codes"
)

type AsynqCronManagerOpts struct {
	SyncInterval int
}

type AsynqQueueManager struct {
	obs       *observibility.Observibility
	server    *asynq.Server
	inspector *asynq.Inspector
	client    *asynq.Client
}

func NewAsynqQueueManager(obs *observibility.Observibility) queue_manager.QueueManager {
	redisConfig := asynq.RedisClientOpt{
		Addr: "localhost:6379",
	}
	asynqConfig := asynq.Config{}
	server := asynq.NewServer(redisConfig, asynqConfig)
	inspector := asynq.NewInspector(redisConfig)
	client := asynq.NewClient(redisConfig)
	return &AsynqQueueManager{
		server:    server,
		obs:       obs,
		inspector: inspector,
		client:    client,
	}
}

func (q *AsynqQueueManager) newTask(task *entity.Task) *asynq.Task {
	payload := map[string]interface{}{
		"url":     task.URL,
		"payload": task.Payload,
		"headers": task.Headers,
		"task_id": task.Id,
	}
	payloadBytes, _ := json.Marshal(payload)
	return asynq.NewTask("task:post", payloadBytes, asynq.MaxRetry(task.MaxRetries), asynq.Timeout(time.Second*time.Duration(task.Timeout)))
}

func (q *AsynqQueueManager) Enqueue(ctx context.Context, task *entity.Task) (string, error) {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.Enqueue")
	defer span.End()

	if task == nil {
		return "", q.handleError(span, app_errors.BadRequest, errors.New("task cannot be nil"), "Invalid input: nil task", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": task.Id,
		"queue":   task.QueueId,
	})

	q.obs.Logger.Debug("Enqueueing task", obs.Field{
		"task_id": task.Id,
		"queue":   task.QueueId,
	})

	tk := q.newTask(task)
	var opts []asynq.Option
	if task.QueueId != "" {
		queueName := task.QueueId
		opts = append(opts, asynq.Queue(queueName))
	}

	taskInfo, err := q.client.Enqueue(tk, opts...)
	if err != nil {
		return "", q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to enqueue task: %w", err),
			"Failed to enqueue task",
			obs.Field{
				"task_id": task.Id,
				"queue":   task.QueueId,
			})
	}

	span.SetStatus(codes.Ok, "Task enqueued successfully")
	q.obs.Logger.Info("Task enqueued successfully", obs.Field{
		"task_id":  task.Id,
		"queue":    task.QueueId,
		"asynq_id": taskInfo.ID,
	})

	return taskInfo.ID, nil
}

func (q *AsynqQueueManager) EnqueueAt(ctx context.Context, task *entity.Task) (string, error) {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.EnqueueAt")
	defer span.End()

	if task == nil {
		return "", q.handleError(span, app_errors.BadRequest, errors.New("task cannot be nil"), "Invalid input: nil task", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": task.Id,
		"queue":   task.QueueId,
	})

	q.obs.Logger.Debug("Enqueueing task at specific time", obs.Field{
		"task_id":      task.Id,
		"scheduled_at": task.ScheduledAt,
	})

	tk := q.newTask(task)

	var opts []asynq.Option
	if task.QueueId != "" {
		queueName := task.QueueId
		opts = append(opts, asynq.Queue(queueName))
	}
	opts = append(opts, asynq.ProcessAt(task.ScheduledAt))

	taskInfo, err := q.client.Enqueue(tk, opts...)
	if err != nil {
		return "", q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to enqueue task: %w", err),
			"Failed to enqueue task at scheduled time",
			obs.Field{
				"task_id":      task.Id,
				"scheduled_at": task.ScheduledAt,
			})
	}

	span.SetStatus(codes.Ok, "Task enqueued successfully")
	q.obs.Logger.Info("Task enqueued at scheduled time successfully", obs.Field{
		"task_id":      task.Id,
		"scheduled_at": task.ScheduledAt,
		"asynq_id":     taskInfo.ID,
	})

	return taskInfo.ID, nil
}

func (q *AsynqQueueManager) EnqueueWithDelay(ctx context.Context, task *entity.Task) (string, error) {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.EnqueueWithDelay")
	defer span.End()

	if task == nil {
		return "", q.handleError(span, app_errors.BadRequest, errors.New("task cannot be nil"), "Invalid input: nil task", obs.Field{})
	}

	now := time.Now()
	var delay time.Duration
	if task.Delayed.After(now) {
		delay = task.Delayed.Sub(now)
	}

	span.SetAttributes(map[string]string{
		"task_id": task.Id,
		"queue":   task.QueueId,
		"delay":   delay.String(),
	})

	q.obs.Logger.Debug("Enqueueing task with delay", obs.Field{
		"task_id": task.Id,
		"delay":   delay.String(),
	})

	tk := q.newTask(task)

	var opts []asynq.Option
	if task.QueueId != "" {
		queueName := task.QueueId
		opts = append(opts, asynq.Queue(queueName))
	}
	opts = append(opts, asynq.ProcessIn(delay))

	taskInfo, err := q.client.Enqueue(tk, opts...)
	if err != nil {
		return "", q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to enqueue task with delay: %w", err),
			"Failed to enqueue task with delay",
			obs.Field{
				"task_id": task.Id,
				"delay":   delay.String(),
			})
	}

	span.SetStatus(codes.Ok, "Task enqueued with delay successfully")
	q.obs.Logger.Info("Task enqueued with delay successfully", obs.Field{
		"task_id":  task.Id,
		"delay":    delay.String(),
		"asynq_id": taskInfo.ID,
	})

	return taskInfo.ID, nil
}

func (q *AsynqQueueManager) Dequeue(ctx context.Context, taskId string, queueName string) error {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.Dequeue")
	defer span.End()

	if taskId == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": taskId,
	})

	q.obs.Logger.Debug("Dequeuing task", obs.Field{
		"task_id": taskId,
	})

	err := q.inspector.DeleteTask(queueName, taskId)
	if err != nil {
		return q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to dequeue active task: %w", err),
			"Failed to dequeue active task",
			obs.Field{
				"task_id": taskId,
			})
	}

	span.SetStatus(codes.Ok, "Task dequeued successfully")
	q.obs.Logger.Info("Task dequeued successfully", obs.Field{
		"task_id": taskId,
	})

	return nil
}

func (q *AsynqQueueManager) UpdateTask(ctx context.Context, task *entity.Task) error {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.UpdateTask")
	defer span.End()

	if task == nil {
		return q.handleError(span, app_errors.BadRequest, errors.New("task cannot be nil"), "Invalid input: nil task", obs.Field{})
	}

	if task.Id == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("task ID cannot be empty"), "Invalid input: missing task ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"task_id": task.Id,
	})

	q.obs.Logger.Debug("Updating task", obs.Field{
		"task_id": task.Id,
	})

	if task.InternalId != "" {
		if err := q.Dequeue(ctx, task.InternalId, task.QueueId); err != nil {
			return q.handleError(span, app_errors.InternalServerError,
				fmt.Errorf("failed to dequeue task for update: %w", err),
				"Failed to dequeue task for update",
				obs.Field{
					"task_id":     task.Id,
					"internal_id": task.InternalId,
				})
		}
	}

	var internalId string
	var err error

	switch task.Type {
	case entity.Schedule:
		internalId, err = q.EnqueueAt(ctx, task)
	case entity.Delay:
		internalId, err = q.EnqueueWithDelay(ctx, task)
	case entity.Instant:
		internalId, err = q.Enqueue(ctx, task)
	case entity.Cron:
		return nil
	default:
		return q.handleError(span, app_errors.BadRequest,
			fmt.Errorf("unknown task type: %s", task.Type),
			"Unknown task type",
			obs.Field{
				"task_id": task.Id,
				"type":    string(task.Type),
			})
	}

	if err != nil {
		return q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to re-enqueue task: %w", err),
			"Failed to re-enqueue task",
			obs.Field{
				"task_id": task.Id,
			})
	}

	task.InternalId = internalId

	span.SetStatus(codes.Ok, "Task updated successfully")
	q.obs.Logger.Info("Task updated successfully", obs.Field{
		"task_id":     task.Id,
		"internal_id": internalId,
	})

	return nil
}

func (q *AsynqQueueManager) Create(ctx context.Context, queue *entity.Queue) error {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.Create")
	defer span.End()

	if queue == nil {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue cannot be nil"), "Invalid input: nil queue", obs.Field{})
	}

	if queue.Name == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue name cannot be empty"), "Invalid input: missing queue name", obs.Field{
			"queue_id": queue.Id,
		})
	}

	if queue.Id == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{
			"queue_name": queue.Name,
		})
	}

	span.SetAttributes(map[string]string{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})

	q.obs.Logger.Debug("Creating queue", obs.Field{
		"queue_id":    queue.Id,
		"queue_name":  queue.Name,
		"priority":    queue.Priority,
		"concurrency": queue.Concurrency,
	})

	queueName := q.getQueueName(queue.Id)
	q.server.AddQueue(queueName, queue.Priority, queue.Concurrency)

	span.SetStatus(codes.Ok, "Queue created successfully")
	q.obs.Logger.Info("Queue created successfully", obs.Field{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})
	return nil
}

func (q *AsynqQueueManager) Update(ctx context.Context, queue *entity.Queue) error {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.Update")
	defer span.End()

	if queue == nil {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue cannot be nil"), "Invalid input: nil queue", obs.Field{})
	}

	if queue.Name == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue name cannot be empty"), "Invalid input: missing queue name", obs.Field{
			"queue_id": queue.Id,
		})
	}

	if queue.Id == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{
			"queue_name": queue.Name,
		})
	}

	if queue.Concurrency == 0 {
		return q.handleError(span, app_errors.BadRequest, errors.New("concurrency cannot be zero"), "Invalid input: zero concurrency", obs.Field{
			"queue_id":   queue.Id,
			"queue_name": queue.Name,
		})
	}

	span.SetAttributes(map[string]string{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})

	q.obs.Logger.Debug("Updating queue", obs.Field{
		"queue_id":    queue.Id,
		"queue_name":  queue.Name,
		"concurrency": queue.Concurrency,
	})

	queueName := q.getQueueName(queue.Id)
	q.server.UpdateQueueConcurrency(queueName, queue.Concurrency)

	span.SetStatus(codes.Ok, "Queue updated successfully")
	q.obs.Logger.Info("Queue updated successfully", obs.Field{
		"queue_id":    queue.Id,
		"queue_name":  queue.Name,
		"concurrency": queue.Concurrency,
	})
	return nil
}

func (q *AsynqQueueManager) Delete(ctx context.Context, queue *entity.Queue) error {
	ctx, span := q.obs.Tracing.StartSpan(ctx, "AsynqQueueManager.Delete")
	defer span.End()

	if queue == nil {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue cannot be nil"), "Invalid input: nil queue", obs.Field{})
	}

	if queue.Id == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue ID cannot be empty"), "Invalid input: missing queue ID", obs.Field{
			"queue_name": queue.Name,
		})
	}

	if queue.Name == "" {
		return q.handleError(span, app_errors.BadRequest, errors.New("queue name cannot be empty"), "Invalid input: missing queue name", obs.Field{
			"queue_id": queue.Id,
		})
	}

	span.SetAttributes(map[string]string{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})

	q.obs.Logger.Debug("Deleting queue", obs.Field{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})

	queueName := q.getQueueName(queue.Id)

	activeTasks, err := q.inspector.ListActiveTasks(queueName)
	if err != nil {
		return q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to list active tasks: %w", err),
			"Failed to list active tasks",
			obs.Field{
				"queue_id":   queue.Id,
				"queue_name": queue.Name,
			})
	}

	if len(activeTasks) > 0 {
		return q.handleError(span, app_errors.BadRequest,
			errors.New("cannot delete queue with active tasks"),
			"Queue has active tasks",
			obs.Field{
				"queue_id":           queue.Id,
				"queue_name":         queue.Name,
				"active_tasks_count": len(activeTasks),
			})
	}

	deleteErr := q.deleteAllTasks(queueName)
	if deleteErr != nil {
		return q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to delete tasks: %w", deleteErr),
			"Failed to delete tasks",
			obs.Field{
				"queue_id":   queue.Id,
				"queue_name": queue.Name,
			})
	}

	if err := q.inspector.DeleteQueue(queueName, true); err != nil {
		return q.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("failed to delete queue: %w", err),
			"Failed to delete queue",
			obs.Field{
				"queue_id":   queue.Id,
				"queue_name": queue.Name,
			})
	}

	span.SetStatus(codes.Ok, "Queue deleted successfully")
	q.obs.Logger.Info("Queue deleted successfully", obs.Field{
		"queue_id":   queue.Id,
		"queue_name": queue.Name,
	})
	return nil
}

func (q *AsynqQueueManager) deleteAllTasks(queueName string) error {
	var err error

	if _, err = q.inspector.DeleteAllScheduledTasks(queueName); err != nil {
		return fmt.Errorf("failed to delete scheduled tasks: %w", err)
	}

	if _, err = q.inspector.DeleteAllRetryTasks(queueName); err != nil {
		return fmt.Errorf("failed to delete retry tasks: %w", err)
	}

	if _, err = q.inspector.DeleteAllPendingTasks(queueName); err != nil {
		return fmt.Errorf("failed to delete pending tasks: %w", err)
	}

	if _, err = q.inspector.DeleteAllArchivedTasks(queueName); err != nil {
		return fmt.Errorf("failed to delete archived tasks: %w", err)
	}

	if _, err = q.inspector.DeleteAllCompletedTasks(queueName); err != nil {
		return fmt.Errorf("failed to delete completed tasks: %w", err)
	}

	return nil
}

func (q *AsynqQueueManager) RunNow(ctx context.Context, task *entity.Task) error {
	q.inspector.RunTask(task.QueueId, task.InternalId)
	return nil
}

func (q *AsynqQueueManager) getQueueName(queueId string) string {
	return fmt.Sprintf("%s", queueId)
}

func (q *AsynqQueueManager) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)
	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	q.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}

type AsynqCronManager struct {
	SyncInterval int
	obs          *observibility.Observibility
	repository   *repository.Repository
}

func NewAsynqCronManager(opts AsynqCronManagerOpts, repository *repository.Repository) queue_manager.CronManager {
	return &AsynqCronManager{
		SyncInterval: opts.SyncInterval,
		repository:   repository,
	}
}

func (m *AsynqCronManager) Start(ctx context.Context) error {
	ctx, span := m.obs.Tracing.StartSpan(ctx, "CronManager.Start")
	defer span.End()

	m.obs.Logger.Info("Starting cron manager", observibility.Field{
		"sync_interval": m.SyncInterval,
	})

	provider := &repositoryConfigProvider{
		repository: *m.repository,
		obs:        m.obs,
	}

	mgr, err := asynq.NewPeriodicTaskManager(
		asynq.PeriodicTaskManagerOpts{
			RedisConnOpt: asynq.RedisClientOpt{
				//TODO: add redis url
				Addr: "",
			},
			PeriodicTaskConfigProvider: provider,
			SyncInterval:               time.Duration(m.SyncInterval) * time.Second,
		})

	if err != nil {
		m.obs.Logger.Error("Failed to create periodic task manager", observibility.Field{
			"error": err.Error(),
		})
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, "Failed to create periodic task manager")
		return fmt.Errorf("failed to create periodic task manager: %w", err)
	}

	// Start the manager
	if err := mgr.Start(); err != nil {
		m.obs.Logger.Error("Failed to start periodic task manager", observibility.Field{
			"error": err.Error(),
		})
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, "Failed to start periodic task manager")
		return fmt.Errorf("failed to start periodic task manager: %w", err)
	}

	m.obs.Logger.Info("Cron manager started successfully", observibility.Field{
		"sync_interval": m.SyncInterval,
	})
	span.SetStatus(codes.Ok, "Cron manager started successfully")

	return nil
}

type repositoryConfigProvider struct {
	repository repository.Repository
	obs        *observibility.Observibility
}

func (p *repositoryConfigProvider) GetConfigs() ([]*asynq.PeriodicTaskConfig, error) {
	ctx, span := p.obs.Tracing.StartSpan(context.Background(), "CronManager.GetConfigs")
	defer span.End()

	p.obs.Logger.Debug("Fetching cron configurations", observibility.Field{})

	filter := repository.TaskFilter{
		IsCron: true,
	}

	opts := repository.QueryOpts{
		Page:  1,
		Limit: 1000,
	}

	result, err := p.repository.GetTasks(ctx, filter, opts)
	if err != nil {
		p.obs.Logger.Error("Failed to fetch cron tasks", observibility.Field{
			"error": err.Error(),
		})
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, "Failed to fetch cron tasks")
		return nil, fmt.Errorf("failed to fetch cron tasks: %w", err)
	}

	tasks := result.Items

	p.obs.Logger.Info("Retrieved cron tasks", observibility.Field{
		"count": len(tasks),
	})

	configs := make([]*asynq.PeriodicTaskConfig, 0, len(tasks))

	for _, task := range tasks {
		if task.CronExpression == "" {
			continue
		}

		payloadData := map[string]interface{}{
			"payload": task.Payload,
			"headers": task.Headers,
			"url":     task.URL,
			"task_id": task.Id,
		}

		payloadBytes, err := json.Marshal(payloadData)
		if err != nil {
			p.obs.Logger.Error("Failed to marshal payload for cron task", observibility.Field{
				"task_id": task.Id,
				"error":   err.Error(),
			})
			span.RecordError(err, nil)
			continue
		}

		config := &asynq.PeriodicTaskConfig{
			Cronspec: task.CronExpression,
			Task: asynq.NewTask(
				"cron:task",
				payloadBytes,
				asynq.TaskID(task.Id),
				asynq.MaxRetry(task.MaxRetries),
				asynq.Queue(task.QueueId),
			),
		}

		configs = append(configs, config)

		p.obs.Logger.Debug("Added cron task config", observibility.Field{
			"task_id":         task.Id,
			"cron_expression": task.CronExpression,
		})
	}

	p.obs.Logger.Info("Generated cron configurations", observibility.Field{
		"count": len(configs),
	})
	span.SetStatus(codes.Ok, "Retrieved cron configurations successfully")

	return configs, nil
}
