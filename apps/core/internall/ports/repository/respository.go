package repository

import (
	"context"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
)

type PaginatedResult[T any] struct {
	Items      []T `json:"items"`
	TotalCount int `json:"totalCount"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"totalPages"`
}

type QueryOpts struct {
	Page  int
	Limit int
}

type UserFilter struct {
	Name  string
	Email string
}
type TaskFilter struct {
	QueueId   string
	Status    entity.Status
	IsCron    bool
	UserId    string
	Type      entity.TaskType
	StartDate time.Time
	EndDate   time.Time
}
type ExecutionFilter struct {
	TaskId    string
	Status    entity.Status
	StartDate time.Time
	EndDate   time.Time
}

type UserRepository interface {
	GetUserById(ctx context.Context, id string) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GetUsers(ctx context.Context, filter UserFilter, opts QueryOpts) (PaginatedResult[*entity.User], error)
	CreateUser(ctx context.Context, user *entity.User) (*entity.User, error)
}

type ProjectRepository interface {
	GetProjectById(ctx context.Context, id string) (*entity.Project, error)
	CreateProject(ctx context.Context, project *entity.Project) (*entity.Project, error)
	GetProjectsByUserId(ctx context.Context, userId string, opts QueryOpts) (PaginatedResult[*entity.Project], error)
}
type TaskRepository interface {
	CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error)
	GetTaskById(ctx context.Context, id string) (*entity.Task, error)
	GetTasks(ctx context.Context, filter TaskFilter, opts QueryOpts) (PaginatedResult[*entity.Task], error)
	UpdateTask(ctx context.Context, task *entity.Task) (*entity.Task, error)
	DeleteTask(ctx context.Context, id string) error
}

type ExecutionRepository interface {
	CreateExecution(ctx context.Context, execution *entity.Execution) (*entity.Execution, error)
	GetExecutionById(ctx context.Context, id string) (*entity.Execution, error)
	GetExecutions(ctx context.Context, filter ExecutionFilter, opts QueryOpts) (PaginatedResult[*entity.Execution], error)
	UpdateExecution(ctx context.Context, execution *entity.Execution) (*entity.Execution, error)
	GetExecutionsByTaskId(ctx context.Context, taskId string, opts QueryOpts) (PaginatedResult[*entity.Execution], error)
}

type APIKeyRepository interface {
	CreateAPIKey(ctx context.Context, apiKey *entity.APIKey) (*entity.APIKey, error)

	GetAPIKeyByHash(ctx context.Context, keyHash string) (*entity.APIKey, error)

	GetAPIKeyById(ctx context.Context, keyId, userId string) (*entity.APIKey, error)

	GetAPIKeysByUserId(ctx context.Context, userId string) ([]*entity.APIKey, error)

	UpdateAPIKey(ctx context.Context, keyId string, updates map[string]interface{}) error

	DeleteAPIKey(ctx context.Context, keyId string) error
}
type QueueRepository interface {
	CreateQueue(ctx context.Context, queue *entity.Queue) (*entity.Queue, error)
	GetQueueById(ctx context.Context, id string) (*entity.Queue, error)
	GetQueuesByEnvironmentId(ctx context.Context, environmentId string, opts QueryOpts) (PaginatedResult[*entity.Queue], error)
	GetQueues(ctx context.Context, filter QueueFilter, opts QueryOpts) (PaginatedResult[*entity.Queue], error)
	UpdateQueue(ctx context.Context, queue *entity.Queue) (*entity.Queue, error)
	DeleteQueue(ctx context.Context, id string) error
}
type QueueFilter struct {
	Name          string
	EnvironmentId string
}
type EnvironmentRepository interface {
	CreateEnvironment(ctx context.Context, environment *entity.Environment) (*entity.Environment, error)
	GetEnvironmentById(ctx context.Context, id string) (*entity.Environment, error)
	GetEnvironmentByName(ctx context.Context, projectId, name string) (*entity.Environment, error)
	GetEnvironmentsByProjectId(ctx context.Context, projectId string, opts QueryOpts) (PaginatedResult[*entity.Environment], error)
	UpdateEnvironment(ctx context.Context, id string, updates map[string]interface{}) error
	DeleteEnvironment(ctx context.Context, id string) error
}
type Repository interface {
	UserRepository
	ProjectRepository
	APIKeyRepository
	EnvironmentRepository
	QueueRepository
	TaskRepository
	ExecutionRepository
}
