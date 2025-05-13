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
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type TaskHandler struct {
	taskService *services.TaskService
	obs         *observibility.Observibility
}

func NewTaskHandler(taskService *services.TaskService, obs *observibility.Observibility) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
		obs:         obs,
	}
}

type CreateTaskRequest struct {
	Name           string                `json:"name" binding:"required"`
	URL            string                `json:"url" binding:"required,url"`
	Payload        string                `json:"payload"`
	Headers        []string              `json:"headers"`
	MaxRetries     int                   `json:"max_retries"`
	Timeout        int                   `json:"timeout"`
	ScheduledAt    int64                 `json:"scheduled_at"` // Unix timestamp in seconds
	DelaySeconds   int                   `json:"delay_seconds"`
	CronExpression string                `json:"cron_expression"`
	WebhookURL     string                `json:"webhook_url"`
	Webhook        entity.WebhookTrigger `json:"webhook_trigger"`
}

type UpdateTaskRequest struct {
	Name           *string                `json:"name"`
	URL            *string                `json:"url"`
	QueueId        *string                `json:"queue_id"`
	Payload        *string                `json:"payload"`
	Headers        *[]string              `json:"headers"`
	MaxRetries     *int                   `json:"max_retries"`
	Timeout        *int                   `json:"timeout"`
	Status         *entity.Status         `json:"status"`
	CronExpression *string                `json:"cron_expression"`
	WebhookURL     *string                `json:"webhook_url"`
	Webhook        *entity.WebhookTrigger `json:"webhook_trigger"`
}

func (h *TaskHandler) CreateTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.CreateTaskHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "Unauthorized")
		utils.ErrorCreator(c, http.StatusUnauthorized, "Unauthorized", false, nil)
		return
	}

	queueId := c.Param("queueId")
	if queueId == "" {
		span.SetStatus(codes.Error, "Missing queue ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Queue ID is required", false, nil)
		return
	}

	var req CreateTaskRequest
	if !utils.ParseAndValidate(&req, c.Request.Body, "Failed to create task", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	var scheduledAt *time.Time
	if req.ScheduledAt > 0 {
		t := time.Unix(req.ScheduledAt, 0)
		scheduledAt = &t
	}

	input := services.CreateTaskInput{
		Name:           req.Name,
		URL:            req.URL,
		QueueId:        queueId,
		Payload:        req.Payload,
		Headers:        req.Headers,
		MaxRetries:     req.MaxRetries,
		Timeout:        req.Timeout,
		ScheduledAt:    scheduledAt,
		DelaySeconds:   req.DelaySeconds,
		CronExpression: req.CronExpression,
		WebhookURL:     req.WebhookURL,
		Webhook:        req.Webhook,
	}

	task, err := h.taskService.CreateTask(ctx, input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to create task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusCreated, "Task created successfully", true, task)
}

func (h *TaskHandler) GetTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.GetTaskHandler")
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

	utils.ResponseCreator(c, http.StatusOK, "Task retrieved successfully", true, task)
}

func (h *TaskHandler) ListTasksHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.ListTasksHandler")
	defer span.End()

	_, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "Unauthorized")
		utils.ErrorCreator(c, http.StatusUnauthorized, "Unauthorized", false, nil)
		return
	}

	queueId := c.Param("queueId")
	statusStr := c.Query("status")
	isCronStr := c.DefaultQuery("is_cron", "false")
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	var status entity.Status
	if statusStr != "" {
		status = entity.Status(statusStr)
	}

	isCron, _ := strconv.ParseBool(isCronStr)

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	result, err := h.taskService.GetTasks(ctx, queueId, status, isCron, page, limit)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list tasks", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Tasks listed successfully", true, result)
}

func (h *TaskHandler) UpdateTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.UpdateTaskHandler")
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

	var req UpdateTaskRequest
	if !utils.ParseAndValidate(&req, c.Request.Body, "Failed to update task", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	input := services.UpdateTaskInput{
		Name:           req.Name,
		URL:            req.URL,
		QueueId:        req.QueueId,
		Payload:        req.Payload,
		Headers:        req.Headers,
		MaxRetries:     req.MaxRetries,
		Timeout:        req.Timeout,
		Status:         req.Status,
		CronExpression: req.CronExpression,
		WebhookURL:     req.WebhookURL,
		Webhook:        req.Webhook,
	}

	task, err := h.taskService.UpdateTask(ctx, taskId, input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to update task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Task updated successfully", true, task)
}

func (h *TaskHandler) DeleteTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.DeleteTaskHandler")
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

	err := h.taskService.DeleteTask(ctx, taskId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to delete task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Task deleted successfully", true, nil)
}

func (h *TaskHandler) RunTaskNowHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.RunTaskNowHandler")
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

	task, err := h.taskService.RunTaskNow(ctx, taskId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to run task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Task scheduled for immediate execution", true, task)
}

func (h *TaskHandler) ListCronTasksHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.ListCronTasksHandler")
	defer span.End()

	// Verify authentication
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

	result, err := h.taskService.GetCronTasks(ctx, page, limit)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list cron tasks", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Cron tasks listed successfully", true, result)
}

func (h *TaskHandler) UpdateCronTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.UpdateCronTaskHandler")
	defer span.End()

	// Verify authentication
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

	var req UpdateTaskRequest
	if !utils.ParseAndValidate(&req, c.Request.Body, "Failed to update cron task", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	input := services.UpdateTaskInput{
		Name:           req.Name,
		URL:            req.URL,
		QueueId:        req.QueueId,
		Payload:        req.Payload,
		Headers:        req.Headers,
		MaxRetries:     req.MaxRetries,
		Timeout:        req.Timeout,
		Status:         req.Status,
		CronExpression: req.CronExpression,
		WebhookURL:     req.WebhookURL,
		Webhook:        req.Webhook,
	}

	task, err := h.taskService.UpdateCronTask(ctx, taskId, input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to update cron task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Cron task updated successfully", true, task)
}

func (h *TaskHandler) DeleteCronTaskHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "TaskHandler.DeleteCronTaskHandler")
	defer span.End()

	// Verify authentication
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

	err := h.taskService.DeleteCronTask(ctx, taskId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to delete cron task", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Cron task deleted successfully", true, nil)
}
