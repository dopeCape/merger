// TODO: implement authorization
package handlers

import (
	"strconv"

	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type EnvironmentHandler struct {
	environmentService *services.EnvironmentService
	obs                *observibility.Observibility
}

func NewEnvironmentHandler(environmentService *services.EnvironmentService, obs *observibility.Observibility) *EnvironmentHandler {
	return &EnvironmentHandler{
		environmentService: environmentService,
		obs:                obs,
	}
}

func (h *EnvironmentHandler) CreateEnvironmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "CreateEnvironmentHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("projectId")
	if projectId == "" {
		span.SetStatus(codes.Error, "Project ID is required")
		utils.ErrorCreator(c, 400, "Project ID is required", false, nil)
		return
	}

	var input entity.CreateEnvironmentInput
	if !utils.ParseAndValidate(&input, c.Request.Body, "Failed to create environment", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	env, err := h.environmentService.CreateEnvironment(ctx, projectId, &input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to create environment", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "Environment created successfully")
	utils.ResponseCreator(c, 201, "Environment created successfully", true, env)
}

func (h *EnvironmentHandler) GetEnvironmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "GetEnvironmentHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("projectId")
	environmentId := c.Param("environmentId")

	if environmentId == "" {
		span.SetStatus(codes.Error, "Environment ID is required")
		utils.ErrorCreator(c, 400, "Environment ID is required", false, nil)
		return
	}

	env, err := h.environmentService.GetEnvironment(ctx, environmentId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get environment", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	if projectId != "" && env.ProjectId != projectId {
		span.SetStatus(codes.Error, "Environment does not belong to project")
		utils.ErrorCreator(c, 404, "Environment not found", false, nil)
		return
	}

	span.SetStatus(codes.Ok, "Environment retrieved successfully")
	utils.ResponseCreator(c, 200, "Environment retrieved successfully", true, env)
}

func (h *EnvironmentHandler) ListEnvironmentsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "ListEnvironmentsHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("projectId")
	if projectId == "" {
		span.SetStatus(codes.Error, "Project ID is required")
		utils.ErrorCreator(c, 400, "Project ID is required", false, nil)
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
	opts := repository.QueryOpts{
		Page:  page,
		Limit: limit,
	}

	result, err := h.environmentService.ListEnvironments(ctx, projectId, opts)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list environments", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "Environments listed successfully")
	utils.ResponseCreator(c, 200, "Environments listed successfully", true, result)
}

func (h *EnvironmentHandler) UpdateEnvironmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "UpdateEnvironmentHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("projectId")
	environmentId := c.Param("environmentId")

	if environmentId == "" {
		span.SetStatus(codes.Error, "Environment ID is required")
		utils.ErrorCreator(c, 400, "Environment ID is required", false, nil)
		return
	}

	var input entity.UpdateEnvironmentInput
	if !utils.ParseAndValidate(&input, c.Request.Body, "Failed to update environment", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	env, err := h.environmentService.UpdateEnvironment(ctx, environmentId, &input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to update environment", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	if projectId != "" && env.ProjectId != projectId {
		span.SetStatus(codes.Error, "Environment does not belong to project")
		utils.ErrorCreator(c, 404, "Environment not found", false, nil)
		return
	}

	span.SetStatus(codes.Ok, "Environment updated successfully")
	utils.ResponseCreator(c, 200, "Environment updated successfully", true, env)
}

func (h *EnvironmentHandler) DeleteEnvironmentHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "DeleteEnvironmentHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	projectId := c.Param("projectId")
	environmentId := c.Param("environmentId")

	if environmentId == "" {
		span.SetStatus(codes.Error, "Environment ID is required")
		utils.ErrorCreator(c, 400, "Environment ID is required", false, nil)
		return
	}

	env, err := h.environmentService.GetEnvironment(ctx, environmentId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get environment", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	if projectId != "" && env.ProjectId != projectId {
		span.SetStatus(codes.Error, "Environment does not belong to project")
		utils.ErrorCreator(c, 404, "Environment not found", false, nil)
		return
	}

	err = h.environmentService.DeleteEnvironment(ctx, environmentId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to delete environment", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "Environment deleted successfully")
	utils.ResponseCreator(c, 200, "Environment deleted successfully", true, nil)
}
