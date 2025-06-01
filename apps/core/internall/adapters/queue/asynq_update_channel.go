package queue

import (
	"context"
	"sync"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
)

var (
	updateChannel chan TaskStatusUpdate
	once          sync.Once
)

func InitTaskUpdateChannel(repo repository.Repository, obs *observibility.Observibility) {
	once.Do(func() {
		updateChannel = make(chan TaskStatusUpdate, 1000)
		go func() {
			for update := range updateChannel {
				ctx := context.Background()
				ctx, span := obs.Tracing.StartSpan(ctx, "TaskUpdateWorker.ProcessUpdate")
				obs.Logger.Debug("Processing task update", observibility.Field{
					"task_id": update.TaskId,
					"status":  string(update.Status),
				})
				if update.TaskId != "" {
					task, err := repo.GetTaskById(ctx, update.TaskId)
					if err != nil {
						obs.Logger.Error("Failed to get task for update", observibility.Field{
							"task_id": update.TaskId,
							"error":   err.Error(),
						})
						span.RecordError(err, nil)
					} else {
						task.Status = update.Status
						if update.Status == entity.Failed {
							task.LastErr = update.Error
							task.LastErrAt = update.CompletedAt
							task.LastStatusCode = update.StatusCode
						} else if update.Status == entity.Success {
							task.SuccessLog = update.SuccessLog
							task.CompletedAt = update.CompletedAt
						}
						if !update.NextExecutionTime.IsZero() {
							task.Next = update.NextExecutionTime
						}
						_, err := repo.UpdateTask(ctx, task)
						if err != nil {
							obs.Logger.Error("Failed to update task", observibility.Field{
								"task_id": update.TaskId,
								"error":   err.Error(),
							})
							span.RecordError(err, nil)
						}
					}
				}
				if update.ExecutionId != "" { // Changed from ExecutionID to ExecutionId
					execution, err := repo.GetExecutionById(ctx, update.ExecutionId) // Changed from ExecutionID to ExecutionId
					if err != nil {
						obs.Logger.Error("Failed to get execution for update", observibility.Field{
							"execution_id": update.ExecutionId, // Changed from ExecutionID to ExecutionId
							"error":        err.Error(),
						})
						span.RecordError(err, nil)
					} else {
						execution.Status = update.Status
						execution.StatusCode = update.StatusCode
						execution.CompletedAt = update.CompletedAt
						if update.Status == entity.Failed {
							execution.Error = update.Error
						} else if update.Status == entity.Success {
							execution.SuccessLog = update.SuccessLog
						}
						// Calculate duration
						duration := execution.CompletedAt.Sub(execution.RanAt).Milliseconds()
						execution.Duration = duration
						_, err := repo.UpdateExecution(ctx, execution)
						if err != nil {
							obs.Logger.Error("Failed to update execution", observibility.Field{
								"execution_id": update.ExecutionId, // Changed from ExecutionID to ExecutionId
								"error":        err.Error(),
							})
							span.RecordError(err, nil)
						}
					}
				}
				span.End()
			}
		}()
	})
}

func EnqueueTaskUpdate(update TaskStatusUpdate) {
	select {
	case updateChannel <- update:
	default:
	}
}
