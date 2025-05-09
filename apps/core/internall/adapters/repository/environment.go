package repository

import (
	"context"
	"errors"
	"math"
	"strconv"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	repo "github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) CreateEnvironment(ctx context.Context, environment *entity.Environment) (*entity.Environment, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateEnvironment")
	defer span.End()

	if environment.ProjectId == "" || environment.Name == "" {
		return nil, r.HandleError("environment", "create", errors.New("invalid environment data"), observibility.Field{
			"environment": environment,
		}, span)
	}

	span.SetAttributes(map[string]string{
		"project_id": environment.ProjectId,
		"name":       environment.Name,
	})

	if err := r.db.WithContext(ctx).Create(environment).Error; err != nil {
		return nil, r.HandleError("environment", "create", err, observibility.Field{
			"project_id": environment.ProjectId,
			"name":       environment.Name,
		}, span)
	}

	span.SetStatus(codes.Ok, "Environment created")
	r.obs.Logger.Info("created environment", observibility.Field{
		"environment_id": environment.Id,
		"project_id":     environment.ProjectId,
		"name":           environment.Name,
	})

	return environment, nil
}

func (r *Repository) GetEnvironmentById(ctx context.Context, id string) (*entity.Environment, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetEnvironmentById")
	defer span.End()

	span.SetAttributes(map[string]string{"environment_id": id})

	var environment entity.Environment
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&environment).Error; err != nil {
		return nil, r.HandleError("environment", "get", err, observibility.Field{
			"environment_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Environment found")
	r.obs.Logger.Info("retrieved environment", observibility.Field{
		"environment_id": environment.Id,
		"project_id":     environment.ProjectId,
	})

	return &environment, nil
}

func (r *Repository) GetEnvironmentByName(ctx context.Context, projectId, name string) (*entity.Environment, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetEnvironmentByName")
	defer span.End()

	span.SetAttributes(map[string]string{
		"project_id": projectId,
		"name":       name,
	})

	var environment entity.Environment
	if err := r.db.WithContext(ctx).Where("project_id = ? AND name = ?", projectId, name).First(&environment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, r.HandleError("environment", "get", errors.New("environment not found"), observibility.Field{
				"project_id": projectId,
				"name":       name,
			}, span)
		}
		return nil, r.HandleError("environment", "get", err, observibility.Field{
			"project_id": projectId,
			"name":       name,
		}, span)
	}

	span.SetStatus(codes.Ok, "Environment found")
	r.obs.Logger.Info("retrieved environment", observibility.Field{
		"environment_id": environment.Id,
		"project_id":     environment.ProjectId,
		"name":           environment.Name,
	})

	return &environment, nil
}

func (r *Repository) GetEnvironmentsByProjectId(ctx context.Context, projectId string, opts repo.QueryOpts) (repo.PaginatedResult[*entity.Environment], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetEnvironmentsByProjectId")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"project_id": projectId,
		"page":       strconv.Itoa(opts.Page),
		"limit":      strconv.Itoa(opts.Limit),
	})

	baseQuery := r.db.WithContext(ctx).Model(&entity.Environment{}).Where("project_id = ?", projectId)

	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("environments", "count", err, observibility.Field{
			"project_id": projectId,
		}, span)
		return repo.PaginatedResult[*entity.Environment]{}, err
	}

	var environments []*entity.Environment
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&environments).Error; err != nil {
		err = r.HandleError("environments", "list", err, observibility.Field{
			"project_id": projectId,
			"page":       opts.Page,
			"limit":      opts.Limit,
		}, span)
		return repo.PaginatedResult[*entity.Environment]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Environments list operation completed")
	r.obs.Logger.Info("retrieved environments", observibility.Field{
		"project_id": projectId,
		"count":      len(environments),
		"total":      totalCount,
	})

	return repo.PaginatedResult[*entity.Environment]{
		Items:      environments,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) UpdateEnvironment(ctx context.Context, id string, updates map[string]interface{}) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.UpdateEnvironment")
	defer span.End()

	span.SetAttributes(map[string]string{"environment_id": id})

	if err := r.db.WithContext(ctx).Model(&entity.Environment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return r.HandleError("environment", "update", err, observibility.Field{
			"environment_id": id,
			"updates":        updates,
		}, span)
	}

	span.SetStatus(codes.Ok, "Environment updated")
	r.obs.Logger.Info("updated environment", observibility.Field{
		"environment_id": id,
	})

	return nil
}

func (r *Repository) DeleteEnvironment(ctx context.Context, id string) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.DeleteEnvironment")
	defer span.End()

	span.SetAttributes(map[string]string{"environment_id": id})

	var env entity.Environment
	if err := r.db.WithContext(ctx).Select("is_default, project_id").Where("id = ?", id).First(&env).Error; err != nil {
		return r.HandleError("environment", "delete", err, observibility.Field{
			"environment_id": id,
		}, span)
	}

	var count int64
	if err := r.db.WithContext(ctx).Model(&entity.Environment{}).Where("project_id = ?", env.ProjectId).Count(&count).Error; err != nil {
		return r.HandleError("environment", "delete", err, observibility.Field{
			"environment_id": id,
			"project_id":     env.ProjectId,
		}, span)
	}

	if count <= 1 {
		return r.HandleError("environment", "delete", errors.New("cannot delete last environment"), observibility.Field{
			"environment_id": id,
			"project_id":     env.ProjectId,
		}, span)
	}

	if err := r.db.WithContext(ctx).Delete(&entity.Environment{}, id).Error; err != nil {
		return r.HandleError("environment", "delete", err, observibility.Field{
			"environment_id": id,
		}, span)
	}

	span.SetStatus(codes.Ok, "Environment deleted")
	r.obs.Logger.Info("deleted environment", observibility.Field{
		"environment_id": id,
		"project_id":     env.ProjectId,
	})

	return nil
}
