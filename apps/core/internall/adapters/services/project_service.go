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

type ProjectService struct {
	obs                *obs.Observibility
	repo               repository.Repository
	environmentService *EnvironmentService
}

func NewProjectService(obs *obs.Observibility, repo repository.Repository, environmentService *EnvironmentService) *ProjectService {
	return &ProjectService{
		obs:                obs,
		repo:               repo,
		environmentService: environmentService,
	}
}

func (s *ProjectService) CreateProject(ctx context.Context, project *entity.Project) (*entity.Project, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ProjectService.CreateProject")
	defer span.End()

	if project.Name == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("project name cannot be empty"),
			"Invalid input: missing project name", obs.Field{
				"project_id": project.Id,
			})
	}

	if project.Id == "" {
		project.Id = uuid.New().String()
	}

	span.SetAttributes(map[string]string{
		"project_id":   project.Id,
		"project_name": project.Name,
	})

	s.obs.Logger.Debug("Creating project", obs.Field{
		"project_id":   project.Id,
		"project_name": project.Name,
	})

	createdProject, err := s.repo.CreateProject(ctx, project)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("Failed to create project: %w", err),
			"Failed to create project", obs.Field{
				"project_id":   project.Id,
				"project_name": project.Name,
			})
	}

	err = s.environmentService.CreateDefaultEnvironments(ctx, createdProject.Id)
	if err != nil {
		s.obs.Logger.Error("Failed to create default environments for project", obs.Field{
			"project_id":   createdProject.Id,
			"project_name": createdProject.Name,
			"error":        err.Error(),
		})
	}

	span.SetStatus(codes.Ok, "Project created successfully")
	s.obs.Logger.Info("Project created successfully", obs.Field{
		"project_id":   createdProject.Id,
		"project_name": createdProject.Name,
	})

	return createdProject, nil
}

func (s *ProjectService) ListProjects(ctx context.Context, userId string, opts repository.QueryOpts) (repository.PaginatedResult[*entity.Project], error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ProjectService.ListProjects")
	defer span.End()

	if userId == "" {
		return repository.PaginatedResult[*entity.Project]{},
			s.handleError(span, app_errors.BadRequest, errors.New("user ID cannot be empty"),
				"Invalid input: missing user ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"user_id": userId,
		"page":    fmt.Sprintf("%d", opts.Page),
		"limit":   fmt.Sprintf("%d", opts.Limit),
	})

	s.obs.Logger.Debug("Listing projects for user", obs.Field{
		"user_id": userId,
		"page":    opts.Page,
		"limit":   opts.Limit,
	})

	result, err := s.repo.GetProjectsByUserId(ctx, userId, opts)
	if err != nil {
		return repository.PaginatedResult[*entity.Project]{},
			s.handleError(span, app_errors.InternalServerError,
				fmt.Errorf("Failed to list projects: %w", err),
				"Failed to list projects", obs.Field{
					"user_id": userId,
					"page":    opts.Page,
					"limit":   opts.Limit,
				})
	}

	span.SetStatus(codes.Ok, "Projects listed successfully")
	s.obs.Logger.Info("Projects listed successfully", obs.Field{
		"user_id":     userId,
		"page":        opts.Page,
		"limit":       opts.Limit,
		"items_count": len(result.Items),
		"total_count": result.TotalCount,
	})

	return result, nil
}

func (s *ProjectService) GetProjectById(ctx context.Context, projectId string) (*entity.Project, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "ProjectService.GetProjectById")
	defer span.End()

	if projectId == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("project ID cannot be empty"),
			"Invalid input: missing project ID", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"project_id": projectId,
	})

	s.obs.Logger.Debug("Getting project by ID", obs.Field{
		"project_id": projectId,
	})

	// Get project from repository
	project, err := s.repo.GetProjectById(ctx, projectId)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError,
			fmt.Errorf("Failed to get project: %w", err),
			"Failed to get project", obs.Field{
				"project_id": projectId,
			})
	}

	if project == nil {
		return nil, s.handleError(span, app_errors.NotFound,
			errors.New("project not found"),
			"Project not found", obs.Field{
				"project_id": projectId,
			})
	}

	span.SetStatus(codes.Ok, "Project retrieved successfully")
	s.obs.Logger.Info("Project retrieved successfully", obs.Field{
		"project_id": project.Id,
	})

	return project, nil
}

func (s *ProjectService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
