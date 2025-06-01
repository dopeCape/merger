package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/codes"
)

const (
	TypeTaskCallback   = "task:post"
	TypeCronCallback   = "cron:task"
	TypeTaskUpdateNext = "task:update_next"
)

// TaskPayload represents the data structure sent in task messages
type TaskPayload struct {
	URL     string   `json:"url"`
	Payload string   `json:"payload"`
	Headers []string `json:"headers"`
	TaskId  string   `json:"task_id"` // Our system's task ID
}

// CronTaskPayload represents the data structure sent in cron task messages
type CronTaskPayload struct {
	URL     string   `json:"url"`
	Payload string   `json:"payload"` // Changed from Body to Payload for consistency
	Headers []string `json:"headers"`
	TaskId  string   `json:"task_id"` // Our system's task ID
}

type TaskStatusUpdate struct {
	TaskId            string        `json:"task_id"`      // Changed from TaskID
	ExecutionId       string        `json:"execution_id"` // Changed from ExecutionID
	Status            entity.Status `json:"status"`
	StatusCode        int           `json:"status_code"`
	Error             string        `json:"error"`
	SuccessLog        string        `json:"success_log"`
	CompletedAt       time.Time     `json:"completed_at"`
	NextExecutionTime time.Time     `json:"next_execution_time"`
}

type TaskHandlerConfig struct {
	RequestTimeout time.Duration `json:"request_timeout"`
	MaxRetries     int           `json:"max_retries"`
	ChannelBuffer  int           `json:"channel_buffer"`
}

type TaskHandler struct {
	obs       *observibility.Observibility
	repo      repository.Repository
	inspector *asynq.Inspector
	client    *http.Client
	config    TaskHandlerConfig
}

func NewTaskHandler(obs *observibility.Observibility, repo repository.Repository, inspector *asynq.Inspector, config TaskHandlerConfig) *TaskHandler {
	return &TaskHandler{
		obs:       obs,
		repo:      repo,
		inspector: inspector,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		config: config,
	}
}

func (h *TaskHandler) HandleTaskCallback(ctx context.Context, t *asynq.Task) error {
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.HandleTaskCallback")
	defer span.End()

	asynqTaskId := t.ResultWriter().TaskID()
	span.SetAttributes(map[string]string{
		"asynq_task_id": asynqTaskId,
		"task_type":     TypeTaskCallback,
	})

	h.obs.Logger.Info("Processing task callback", observibility.Field{
		"asynq_task_id": asynqTaskId,
	})

	// Parse payload
	var p TaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		h.obs.Logger.Error("Failed to unmarshal task payload", observibility.Field{
			"asynq_task_id": asynqTaskId,
			"error":         err.Error(),
		})
		span.RecordError(err, nil)
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}

	// Use our system's task ID from the payload
	taskId := p.TaskId

	execution := &entity.Execution{
		Id:     uuid.New().String(),
		TaskId: taskId, // Use our system's task ID
		Status: entity.Active,
		RanAt:  time.Now(),
	}
	execution, err := h.repo.CreateExecution(ctx, execution)
	if err != nil {
		h.obs.Logger.Error("Failed to create execution record", observibility.Field{
			"task_id": taskId,
			"error":   err.Error(),
		})
		span.RecordError(err, nil)
		// Continue processing even if we can't save the execution
	}

	// Update task status to active
	EnqueueTaskUpdate(TaskStatusUpdate{
		TaskId: taskId, // Use our system's task ID
		Status: entity.Active,
	})

	// Create HTTP request - use p.Payload instead of p.Body
	bodyReader := bytes.NewReader([]byte(p.Payload))
	//TODO: fix thiss
	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "POST", p.URL, bodyReader)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, 0, "Failed to create HTTP request")
		return err
	}

	req.Header.Add("Content-Type", "application/json")
	for _, headerValue := range p.Headers {
		parts := strings.SplitN(headerValue, ":", 2)
		if len(parts) == 2 {
			req.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}

	// Execute request
	span.SetAttributes(map[string]string{
		"url": p.URL,
	})

	h.obs.Logger.Debug("Sending HTTP request", observibility.Field{
		"task_id": taskId,
		"url":     p.URL,
	})

	startTime := time.Now()
	res, err := h.client.Do(req)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, 0, "HTTP request failed")
		return err
	}
	defer res.Body.Close()

	// Read response
	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, res.StatusCode, "Failed to read response body")
		return err
	}

	h.obs.Logger.Debug("Received HTTP response", observibility.Field{
		"task_id":         taskId,
		"status_code":     res.StatusCode,
		"response_length": len(bodyBytes),
	})

	// Check status code
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		errorMsg := fmt.Sprintf("HTTP request failed with status %d", res.StatusCode)
		err := fmt.Errorf("%s: %s", errorMsg, string(bodyBytes))
		h.handleExecutionFailure(ctx, span, t, execution, err, res.StatusCode, errorMsg)
		return err
	}

	completedAt := time.Now()
	duration := completedAt.Sub(startTime).Milliseconds()

	update := TaskStatusUpdate{
		TaskId:      taskId,
		ExecutionId: execution.Id,
		Status:      entity.Success,
		StatusCode:  res.StatusCode,
		SuccessLog:  string(bodyBytes),
		CompletedAt: completedAt,
	}

	EnqueueTaskUpdate(update)

	h.obs.Logger.Info("Task executed successfully", observibility.Field{
		"task_id":     taskId,
		"duration_ms": duration,
	})

	span.SetStatus(codes.Ok, "Task executed successfully")
	return nil
}

func (h *TaskHandler) HandleCronCallback(ctx context.Context, t *asynq.Task) error {
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.HandleCronCallback")
	defer span.End()

	asynqTaskId := t.ResultWriter().TaskID()
	span.SetAttributes(map[string]string{
		"asynq_task_id": asynqTaskId,
		"task_type":     TypeCronCallback,
	})

	h.obs.Logger.Info("Processing cron task callback", observibility.Field{
		"asynq_task_id": asynqTaskId,
	})

	// Parse payload
	var p CronTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		h.obs.Logger.Error("Failed to unmarshal cron task payload", observibility.Field{
			"asynq_task_id": asynqTaskId,
			"error":         err.Error(),
		})
		span.RecordError(err, nil)
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}

	// Use our system's task ID from the payload
	taskId := p.TaskId

	// Create execution record
	execution := &entity.Execution{
		Id:     uuid.New().String(),
		TaskId: taskId,
		Status: entity.Active,
		RanAt:  time.Now(),
	}

	execution, err := h.repo.CreateExecution(ctx, execution)
	if err != nil {
		h.obs.Logger.Error("Failed to create execution record", observibility.Field{
			"task_id": taskId,
			"error":   err.Error(),
		})
		span.RecordError(err, nil)
		// Continue processing even if we can't save the execution
	}

	// Update task status to active
	EnqueueTaskUpdate(TaskStatusUpdate{
		TaskId: taskId,
		Status: entity.Active,
	})

	// Start background process to update next execution time
	go func() {
		// Small delay to let scheduler update the next execution time
		time.Sleep(200 * time.Millisecond)

		_, inspectorSpan := h.obs.Tracing.StartSpan(context.Background(), "TaskHandler.UpdateNextExecution")
		defer inspectorSpan.End()

		// Get next execution time from inspector
		queueName := "default" // Consider making this configurable or retrieving from task
		taskInfo, err := h.inspector.GetTaskInfo(queueName, asynqTaskId)
		if err != nil {
			h.obs.Logger.Error("Failed to get task info for next execution time", observibility.Field{
				"task_id":       taskId,
				"asynq_task_id": asynqTaskId,
				"error":         err.Error(),
			})
			inspectorSpan.RecordError(err, nil)
			return
		}

		// Update next execution time if available
		if !taskInfo.NextProcessAt.IsZero() {
			EnqueueTaskUpdate(TaskStatusUpdate{
				TaskId:            taskId,
				NextExecutionTime: taskInfo.NextProcessAt,
			})

			h.obs.Logger.Info("Updated next execution time", observibility.Field{
				"task_id":        taskId,
				"next_execution": taskInfo.NextProcessAt.Format(time.RFC3339),
			})
		}
	}()

	// Create HTTP request
	bodyReader := bytes.NewReader([]byte(p.Payload))
	reqCtx, cancel := context.WithTimeout(ctx, h.config.RequestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "POST", p.URL, bodyReader)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, 0, "Failed to create HTTP request")
		return err
	}

	// Set headers
	req.Header.Add("Content-Type", "application/json")
	for _, headerValue := range p.Headers {
		parts := strings.SplitN(headerValue, ":", 2)
		if len(parts) == 2 {
			req.Header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		}
	}

	// Execute request
	span.SetAttributes(map[string]string{
		"url": p.URL,
	})

	h.obs.Logger.Debug("Sending HTTP request", observibility.Field{
		"task_id": taskId,
		"url":     p.URL,
	})

	startTime := time.Now()
	res, err := h.client.Do(req)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, 0, "HTTP request failed")
		return err
	}
	defer res.Body.Close()

	// Read response
	bodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		h.handleExecutionFailure(ctx, span, t, execution, err, res.StatusCode, "Failed to read response body")
		return err
	}

	requestDuration := time.Since(startTime)
	h.obs.Logger.Debug("Received HTTP response", observibility.Field{
		"task_id":         taskId,
		"status_code":     res.StatusCode,
		"response_length": len(bodyBytes),
		"duration_ms":     requestDuration.Milliseconds(),
	})

	// Check status code
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		errorMsg := fmt.Sprintf("HTTP request failed with status %d", res.StatusCode)
		err := fmt.Errorf("%s: %s", errorMsg, string(bodyBytes))
		h.handleExecutionFailure(ctx, span, t, execution, err, res.StatusCode, errorMsg)
		return err
	}

	// Update execution and task status on success
	completedAt := time.Now()

	// Create success update
	update := TaskStatusUpdate{
		TaskId:      taskId,
		ExecutionId: execution.Id,
		Status:      entity.Success,
		StatusCode:  res.StatusCode,
		SuccessLog:  string(bodyBytes),
		CompletedAt: completedAt,
	}

	EnqueueTaskUpdate(update)

	span.SetStatus(codes.Ok, "Cron task executed successfully")
	return nil
}

// HandleTaskNextUpdate updates task's next execution time
func (h *TaskHandler) HandleTaskNextUpdate(ctx context.Context, t *asynq.Task) error {
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.HandleTaskNextUpdate")
	defer span.End()

	var taskData struct {
		TaskId    string `json:"task_id"` // Changed from TaskID
		QueueName string `json:"queue_name"`
	}

	if err := json.Unmarshal(t.Payload(), &taskData); err != nil {
		h.obs.Logger.Error("Failed to unmarshal task update payload", observibility.Field{
			"error": err.Error(),
		})
		span.RecordError(err, nil)
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}

	span.SetAttributes(map[string]string{
		"task_id":    taskData.TaskId,
		"queue_name": taskData.QueueName,
	})

	// Get task info from inspector
	taskInfo, err := h.inspector.GetTaskInfo(taskData.QueueName, taskData.TaskId)
	if err != nil {
		h.obs.Logger.Error("Failed to get task info from inspector", observibility.Field{
			"task_id":    taskData.TaskId,
			"queue_name": taskData.QueueName,
			"error":      err.Error(),
		})
		span.RecordError(err, nil)
		return fmt.Errorf("task not found: %v", asynq.SkipRetry)
	}

	// Update task next execution time
	if !taskInfo.NextProcessAt.IsZero() {
		EnqueueTaskUpdate(TaskStatusUpdate{
			TaskId:            taskData.TaskId,
			NextExecutionTime: taskInfo.NextProcessAt,
		})

		h.obs.Logger.Info("Updated task next execution time", observibility.Field{
			"task_id":        taskData.TaskId,
			"next_execution": taskInfo.NextProcessAt,
		})
	} else {
		h.obs.Logger.Debug("No next execution time found", observibility.Field{
			"task_id": taskData.TaskId,
		})
	}

	return nil
}

func (h *TaskHandler) updateNextExecutionTime(taskId, queueName string) {
	time.Sleep(200 * time.Millisecond)

	_, span := h.obs.Tracing.StartSpan(context.Background(), "TaskHandler.updateNextExecutionTime")
	defer span.End()

	taskInfo, err := h.inspector.GetTaskInfo(queueName, taskId)
	if err != nil {
		h.obs.Logger.Error("Failed to get task info from inspector", observibility.Field{
			"task_id":    taskId,
			"queue_name": queueName,
			"error":      err.Error(),
		})
		span.RecordError(err, nil)
		return
	}

	if !taskInfo.NextProcessAt.IsZero() {
		EnqueueTaskUpdate(TaskStatusUpdate{
			TaskId:            taskId,
			NextExecutionTime: taskInfo.NextProcessAt,
		})

		h.obs.Logger.Info("Updated task next execution time", observibility.Field{
			"task_id":        taskId,
			"next_execution": taskInfo.NextProcessAt,
		})
	}
}

func (h *TaskHandler) handleExecutionFailure(ctx context.Context, span observibility.Span, t *asynq.Task, execution *entity.Execution, err error, statusCode int, errorMsg string) {
	asynqTaskId := t.ResultWriter().TaskID()
	taskId := execution.TaskId // Use our system's task ID from the execution record

	span.RecordError(err, nil)
	span.SetStatus(codes.Error, errorMsg)

	h.obs.Logger.Error(errorMsg, observibility.Field{
		"task_id":       taskId,
		"asynq_task_id": asynqTaskId,
		"error":         err.Error(),
		"status_code":   statusCode,
	})

	if err != nil {
		t.ResultWriter().Write([]byte(err.Error()))
	}

	completedAt := time.Now()

	// Create failure update
	update := TaskStatusUpdate{
		TaskId:      taskId,
		ExecutionId: execution.Id,
		Status:      entity.Failed,
		StatusCode:  statusCode,
		Error:       err.Error(),
		CompletedAt: completedAt,
	}

	EnqueueTaskUpdate(update)
}
