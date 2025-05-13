package queue_manager

import (
	"github.com/dopeCape/merger/internall/ports/entity"
	"golang.org/x/net/context"
)

type QueueManager interface {
	Enqueue(ctx context.Context, task *entity.Task) (string, error)
	EnqueueAt(ctx context.Context, task *entity.Task) (string, error)
	EnqueueWithDelay(ctx context.Context, task *entity.Task) (string, error)
	Dequeue(ctx context.Context, taskId string, queueId string) error
	UpdateTask(ctx context.Context, task *entity.Task) error
	Create(ctx context.Context, queue *entity.Queue) error
	Update(ctx context.Context, queue *entity.Queue) error
	Delete(ctx context.Context, queue *entity.Queue) error
	RunNow(ctx context.Context, task *entity.Task) error
}

type CronManager interface {
	Start(ctx context.Context) error
}
