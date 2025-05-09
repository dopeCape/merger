// TODO: implement authorization
package handlers

import (
	"strconv"

	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/middlewares"
	utils "github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type CreateProjectSchema struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
}

type ProjectHandler struct {
	projectService *services.ProjectService
	obs            *observibility.Observibility
}

func NewProjectHandler(projectService *services.ProjectService, obs *observibility.Observibility) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
		obs:            obs,
	}
}

// FIX: Implement unique project name
func (p *ProjectHandler) CreateProjectHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := p.obs.Tracing.StartSpan(ctx, "CreateProjectHandler")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}
	var body CreateProjectSchema
	if !utils.ParseAndValidate(&body, c.Request.Body, "Failed to create project", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}
	project := &entity.Project{
		Name:   body.Name,
		UserId: user.ID,
	}
	createdProject, err := p.projectService.CreateProject(ctx, project)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to create project", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "Project created successfully")
	utils.ResponseCreator(c, 201, "Project created successfully", true, createdProject)
}

func (p *ProjectHandler) ListProjectsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := p.obs.Tracing.StartSpan(ctx, "ListProjectsHandler")
	defer span.End()

	// Get authenticated user
	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 20
	}

	span.SetAttributes(map[string]string{
		"user_id": user.ID,
		"page":    pageStr,
		"limit":   limitStr,
	})

	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := p.projectService.ListProjects(ctx, user.ID, opts)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list projects", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "Projects listed successfully")
	utils.ResponseCreator(c, 200, "Projects retrieved successfully", true, result)
}

func (p *ProjectHandler) GetProjectHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := p.obs.Tracing.StartSpan(ctx, "GetProjectHandler")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("id")
	if projectId == "" {
		span.SetStatus(codes.Error, "Project ID is required")
		utils.ErrorCreator(c, 400, "Project ID is required", false, nil)
		return
	}

	span.SetAttributes(map[string]string{
		"user_id":    user.ID,
		"project_id": projectId,
	})

	project, err := p.projectService.GetProjectById(ctx, projectId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get project", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	if project.UserId != user.ID {
		span.SetStatus(codes.Error, "Forbidden: User doesn't own this project")
		utils.ErrorCreator(c, 403, "Forbidden", false, nil)
		return
	}

	span.SetStatus(codes.Ok, "Project retrieved successfully")
	utils.ResponseCreator(c, 200, "Project retrieved successfully", true, project)
}
