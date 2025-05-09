package repository

import (
	"context"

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

type APIKeyRepository interface {
	CreateAPIKey(ctx context.Context, apiKey *entity.APIKey) (*entity.APIKey, error)

	GetAPIKeyByHash(ctx context.Context, keyHash string) (*entity.APIKey, error)

	GetAPIKeyById(ctx context.Context, keyId, userId string) (*entity.APIKey, error)

	GetAPIKeysByUserId(ctx context.Context, userId string) ([]*entity.APIKey, error)

	UpdateAPIKey(ctx context.Context, keyId string, updates map[string]interface{}) error

	DeleteAPIKey(ctx context.Context, keyId string) error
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
}
