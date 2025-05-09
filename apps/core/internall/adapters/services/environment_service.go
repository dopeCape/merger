package services

import (
	"context"
	"errors"
	"fmt"

	app_errors "github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
)

type EnvironmentService struct {
	obs  *obs.Observibility
	repo repository.Repository
}

func NewEnvironmentService(obs *obs.Observibility, repo repository.Repository) *EnvironmentService {
	return &EnvironmentService{
		obs:  obs,
		repo: repo,
	}
}

func (s *EnvironmentService) CreateEnvironment(ctx context.Context, projectId string, input *entity.CreateEnvironmentInput) (*entity.Environment, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.CreateEnvironment")
	defer span.End()

	if input.Name == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("environment name is required"),
			"Invalid input: missing environment name", obs.Field{
				"project_id": projectId,
			})
	}

	span.SetAttributes(map[string]string{
		"project_id": projectId,
		"env_name":   input.Name,
	})

	_, err := s.repo.GetProjectById(ctx, projectId)
	if err != nil {
		return nil, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to find project: %w", err),
			"Project not found", obs.Field{
				"project_id": projectId,
			})
	}

	existingEnv, err := s.repo.GetEnvironmentByName(ctx, projectId, input.Name)
	if err == nil && existingEnv != nil {
		return nil, s.handleError(span, app_errors.BadRequest, fmt.Errorf("Environment with name %s already exists", input.Name),
			"Environment with this name already exists", obs.Field{
				"project_id": projectId,
				"env_name":   input.Name,
			})
	}

	env := &entity.Environment{
		Id:        uuid.New().String(),
		Name:      input.Name,
		ProjectId: projectId,
	}

	createdEnv, err := s.repo.CreateEnvironment(ctx, env)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to create environment: %w", err),
			"Failed to create environment", obs.Field{
				"project_id": projectId,
				"env_name":   input.Name,
			})
	}

	span.SetStatus(codes.Ok, "Environment created successfully")
	s.obs.Logger.Info("Environment created successfully", obs.Field{
		"project_id":     projectId,
		"environment_id": createdEnv.Id,
		"name":           createdEnv.Name,
	})

	return createdEnv, nil
}

func (s *EnvironmentService) GetEnvironment(ctx context.Context, environmentId string) (*entity.Environment, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.GetEnvironment")
	defer span.End()

	span.SetAttributes(map[string]string{
		"environment_id": environmentId,
	})

	environment, err := s.repo.GetEnvironmentById(ctx, environmentId)
	if err != nil {
		return nil, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to get environment: %w", err),
			"Environment not found", obs.Field{
				"environment_id": environmentId,
			})
	}

	span.SetStatus(codes.Ok, "Environment retrieved successfully")
	return environment, nil
}

func (s *EnvironmentService) GetEnvironmentByName(ctx context.Context, projectId, name string) (*entity.Environment, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.GetEnvironmentByName")
	defer span.End()

	span.SetAttributes(map[string]string{
		"project_id": projectId,
		"name":       name,
	})

	environment, err := s.repo.GetEnvironmentByName(ctx, projectId, name)
	if err != nil {
		return nil, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to get environment: %w", err),
			"Environment not found", obs.Field{
				"project_id": projectId,
				"name":       name,
			})
	}

	span.SetStatus(codes.Ok, "Environment retrieved successfully")
	return environment, nil
}

func (s *EnvironmentService) ListEnvironments(ctx context.Context, projectId string, opts repository.QueryOpts) (repository.PaginatedResult[*entity.Environment], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.ListEnvironments")
	defer span.End()

	span.SetAttributes(map[string]string{
		"project_id": projectId,
	})

	// Check if project exists
	_, err := s.repo.GetProjectById(ctx, projectId)
	if err != nil {
		return repository.PaginatedResult[*entity.Environment]{}, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to find project: %w", err),
			"Project not found", obs.Field{
				"project_id": projectId,
			})
	}

	environments, err := s.repo.GetEnvironmentsByProjectId(ctx, projectId, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Environment]{}, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to list environments: %w", err),
			"Failed to list environments", obs.Field{
				"project_id": projectId,
			})
	}

	span.SetStatus(codes.Ok, "Environments listed successfully")
	return environments, nil
}

func (s *EnvironmentService) UpdateEnvironment(ctx context.Context, environmentId string, input *entity.UpdateEnvironmentInput) (*entity.Environment, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.UpdateEnvironment")
	defer span.End()

	span.SetAttributes(map[string]string{
		"environment_id": environmentId,
	})

	environment, err := s.repo.GetEnvironmentById(ctx, environmentId)
	if err != nil {
		return nil, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to find environment: %w", err),
			"Environment not found", obs.Field{
				"environment_id": environmentId,
			})
	}

	updates := make(map[string]interface{})

	if input.Name != nil {
		if *input.Name != environment.Name {
			existingEnv, err := s.repo.GetEnvironmentByName(ctx, environment.ProjectId, *input.Name)
			if err == nil && existingEnv != nil {
				return nil, s.handleError(span, app_errors.BadRequest, fmt.Errorf("Environment with name %s already exists", *input.Name),
					"Environment with this name already exists", obs.Field{
						"project_id": environment.ProjectId,
						"env_name":   *input.Name,
					})
			}
			updates["name"] = *input.Name
		}
	}

	if len(updates) > 0 {
		err = s.repo.UpdateEnvironment(ctx, environmentId, updates)
		if err != nil {
			return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to update environment: %w", err),
				"Failed to update environment", obs.Field{
					"environment_id": environmentId,
				})
		}

		environment, err = s.repo.GetEnvironmentById(ctx, environmentId)
		if err != nil {
			return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get updated environment: %w", err),
				"Failed to get updated environment", obs.Field{
					"environment_id": environmentId,
				})
		}
	}

	span.SetStatus(codes.Ok, "Environment updated successfully")
	return environment, nil
}

func (s *EnvironmentService) DeleteEnvironment(ctx context.Context, environmentId string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.DeleteEnvironment")
	defer span.End()

	span.SetAttributes(map[string]string{
		"environment_id": environmentId,
	})

	environment, err := s.repo.GetEnvironmentById(ctx, environmentId)
	if err != nil {
		return s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to find environment: %w", err),
			"Environment not found", obs.Field{
				"environment_id": environmentId,
			})
	}

	err = s.repo.DeleteEnvironment(ctx, environmentId)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to delete environment: %w", err),
			"Failed to delete environment", obs.Field{
				"environment_id": environmentId,
				"project_id":     environment.ProjectId,
			})
	}

	span.SetStatus(codes.Ok, "Environment deleted successfully")
	return nil
}

func (s *EnvironmentService) CreateDefaultEnvironments(ctx context.Context, projectId string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "EnvironmentService.CreateDefaultEnvironments")
	defer span.End()

	span.SetAttributes(map[string]string{
		"project_id": projectId,
	})

	devEnv := &entity.Environment{
		Id:        uuid.New().String(),
		Name:      "Development",
		ProjectId: projectId,
	}

	_, err := s.repo.CreateEnvironment(ctx, devEnv)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to create Development environment: %w", err),
			"Failed to create Development environment", obs.Field{
				"project_id": projectId,
			})
	}

	prodEnv := &entity.Environment{
		Id:        uuid.New().String(),
		Name:      "Production",
		ProjectId: projectId,
	}

	_, err = s.repo.CreateEnvironment(ctx, prodEnv)
	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to create Production environment: %w", err),
			"Failed to create Production environment", obs.Field{
				"project_id": projectId,
			})
	}

	span.SetStatus(codes.Ok, "Default environments created successfully")
	s.obs.Logger.Info("Default environments created successfully", obs.Field{
		"project_id": projectId,
	})

	return nil
}

func (s *EnvironmentService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
