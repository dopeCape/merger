package queue

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/hibiken/asynq"
)

type TaskHandlerOpts struct {
	RequestTimeout time.Duration
	ChannelBuffer  int
}

type TaskWorker struct {
	handler *TaskHandler
	server  *asynq.Server
	mux     *asynq.ServeMux
	obs     *observibility.Observibility
	repo    repository.Repository
	opts    TaskHandlerOpts
}

func NewTaskWorker(
	handler *TaskHandler,
	obs *observibility.Observibility,
	repo repository.Repository,
	opts TaskHandlerOpts,
) *TaskWorker {
	worker := &TaskWorker{
		handler: handler,
		obs:     obs,
		repo:    repo,
		opts:    opts,
		mux:     asynq.NewServeMux(),
	}

	return worker
}

func (w *TaskWorker) Start() error {
	ctx := context.Background()

	w.obs.Logger.Info("Fetching queues from database", observibility.Field{})
	queues, err := w.fetchQueuesFromDB(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch queues: %w", err)
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisOpt := asynq.RedisClientOpt{
		Addr: redisAddr,
	}

	concurrency, _ := strconv.Atoi(os.Getenv("CONCURRENCY"))
	if concurrency <= 0 {
		concurrency = 10
	}

	queueConfig := make(map[string]int)
	for _, queue := range queues {
		queueName := getQueueName(queue.Id)
		priority := queue.Priority
		if priority <= 0 {
			priority = 1
		}
		queueConfig[queueName] = priority

		w.obs.Logger.Info("Added queue configuration", observibility.Field{
			"queue_name": queueName,
			"priority":   priority,
		})
	}

	w.server = asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency:          concurrency,
			Queues:               queueConfig,
			ListenForQueueUpdate: true,
		},
	)

	w.mux.HandleFunc(TypeTaskCallback, w.handler.HandleTaskCallback)
	w.mux.HandleFunc(TypeCronCallback, w.handler.HandleCronCallback)
	w.mux.HandleFunc(TypeTaskUpdateNext, w.handler.HandleTaskNextUpdate)

	w.obs.Logger.Info("Starting task worker", observibility.Field{
		"concurrency": concurrency,
		"queues":      len(queueConfig),
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- w.server.Run(w.mux)
	}()

	select {
	case err := <-errCh:
		w.obs.Logger.Error("Server error", observibility.Field{
			"error": err.Error(),
		})
		return err
	case <-ctx.Done():
		w.obs.Logger.Info("Shutting down gracefully...", observibility.Field{})
		w.server.Shutdown()
		w.obs.Logger.Info("Worker stopped", observibility.Field{})
		return nil
	}
}

func (w *TaskWorker) fetchQueuesFromDB(ctx context.Context) ([]*entity.Queue, error) {

	opts := repository.QueryOpts{
		Page:  1,
		Limit: 1000,
	}

	result, err := w.repo.GetQueues(ctx, repository.QueueFilter{}, opts)
	if err != nil {
		w.obs.Logger.Error("Failed to fetch queues", observibility.Field{
			"error": err.Error(),
		})
		return nil, err
	}

	return result.Items, nil
}

func getQueueName(queueId string) string {
	return fmt.Sprintf("%s", queueId)
}
