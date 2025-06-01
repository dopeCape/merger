package handlers

import (
	"net/http"
	"strconv"
	"time"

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

type ExecutionHandler struct {
	executionService *services.ExecutionService
	taskService      *services.TaskService
	obs              *observibility.Observibility
}

func NewExecutionHandler(executionService *services.ExecutionService, taskService *services.TaskService, obs *observibility.Observibility) *ExecutionHandler {
	return &ExecutionHandler{
		executionService: executionService,
		taskService:      taskService,
		obs:              obs,
	}
}

func (h *ExecutionHandler) GetExecutionHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "ExecutionHandler.GetExecutionHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "Unauthorized")
		utils.ErrorCreator(c, http.StatusUnauthorized, "Unauthorized", false, nil)
		return
	}

	executionId := c.Param("executionId")
	if executionId == "" {
		span.SetStatus(codes.Error, "Missing execution ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Execution ID is required", false, nil)
		return
	}

	execution, err := h.executionService.GetExecutionById(ctx, executionId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get execution", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Execution retrieved successfully", true, execution)
}

func (h *ExecutionHandler) ListExecutionsByTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "ExecutionHandler.ListExecutionsByTaskHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "Unauthorized")
		utils.ErrorCreator(c, http.StatusUnauthorized, "Unauthorized", false, nil)
		return
	}

	taskId := c.Param("taskId")
	if taskId == "" {
		span.SetStatus(codes.Error, "Missing task ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Task ID is required", false, nil)
		return
	}

	// Parse pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	// Get the task first to verify it exists
	task, err := h.taskService.GetTaskById(ctx, taskId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	result, err := h.executionService.GetExecutionsByTaskId(ctx, taskId, page, limit)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list executions", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	response := gin.H{
		"executions": result,
		"task":       task,
	}

	utils.ResponseCreator(c, http.StatusOK, "Executions listed successfully", true, response)
}

func (h *ExecutionHandler) ListRecentExecutionsHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "ExecutionHandler.ListRecentExecutionsHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "Unauthorized")
		utils.ErrorCreator(c, http.StatusUnauthorized, "Unauthorized", false, nil)
		return
	}

	// Parse pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	// Parse status filter
	statusStr := c.Query("status")
	var status entity.Status
	if statusStr != "" {
		status = entity.Status(statusStr)
	}

	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	var startDate, endDate time.Time
	if startDateStr != "" {
		parsedStartDate, err := time.Parse(time.RFC3339, startDateStr)
		if err == nil {
			startDate = parsedStartDate
		}
	}

	if endDateStr != "" {
		parsedEndDate, err := time.Parse(time.RFC3339, endDateStr)
		if err == nil {
			endDate = parsedEndDate
		}
	}

	var result repository.PaginatedResult[*entity.Execution]

	if !startDate.IsZero() || !endDate.IsZero() || status != "" {
		result, err = h.executionService.GetExecutions(ctx, status, startDate, endDate, page, limit)
	} else {
		result, err = h.executionService.GetRecentExecutions(ctx, page, limit)
	}

	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list executions", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Executions listed successfully", true, result)
}
