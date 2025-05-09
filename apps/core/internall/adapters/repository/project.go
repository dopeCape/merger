package repository

import (
	"context"
	"math"
	"strconv"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) GetProjectById(ctx context.Context, id string) (*entity.Project, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetProjectById")
	defer span.End()
	span.SetAttributes(map[string]string{"project_id": id})
	var project entity.Project
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&project).Error; err != nil {
		return nil, r.HandleError("project", "get", err, observibility.Field{
			"project_id": id,
		}, span)
	}
	span.SetStatus(codes.Ok, "Project found")
	r.obs.Logger.Info("retrieved project", observibility.Field{
		"project_id": project.Id,
	})
	return &project, nil
}

func (r *Repository) CreateProject(ctx context.Context, project *entity.Project) (*entity.Project, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateProject")
	defer span.End()
	span.SetAttributes(map[string]string{"project_id": project.Id})
	if err := r.db.WithContext(ctx).Create(project).Error; err != nil {
		err = r.HandleError("project", "create", err, observibility.Field{
			"project_id": project.Id,
			"name":       project.Name,
		}, span)
		return nil, err
	}
	span.SetStatus(codes.Ok, "Project created")
	r.obs.Logger.Info("created project", observibility.Field{
		"project_id": project.Id,
	})
	return project, nil
}

func (r *Repository) GetProjectsByUserId(ctx context.Context, userId string, opts repository.QueryOpts) (repository.PaginatedResult[*entity.Project], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetProjectsByUserId")
	defer span.End()

	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}

	span.SetAttributes(map[string]string{
		"user_id": userId,
		"page":    strconv.Itoa(opts.Page),
		"limit":   strconv.Itoa(opts.Limit),
	})

	baseQuery := r.db.WithContext(ctx).Model(&entity.Project{}).Where("user_id = ?", userId)

	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("projects", "count", err, observibility.Field{
			"user_id": userId,
		}, span)
		return repository.PaginatedResult[*entity.Project]{}, err
	}

	var projects []*entity.Project
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&projects).Error; err != nil {
		err = r.HandleError("projects", "list", err, observibility.Field{
			"user_id": userId,
			"page":    opts.Page,
			"limit":   opts.Limit,
		}, span)
		return repository.PaginatedResult[*entity.Project]{}, err
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))

	span.SetStatus(codes.Ok, "Projects list operation completed")
	r.obs.Logger.Info("retrieved projects", observibility.Field{
		"user_id": userId,
		"page":    opts.Page,
		"limit":   opts.Limit,
		"count":   len(projects),
		"total":   totalCount,
	})

	return repository.PaginatedResult[*entity.Project]{
		Items:      projects,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}
