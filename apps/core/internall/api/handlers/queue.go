package handlers

import (
	"net/http"
	"strconv"

	"github.com/dopeCape/merger/internall/adapters/services"
	utils "github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type QueueHandler struct {
	queueService *services.QueueService
	obs          *observibility.Observibility
}

func NewQueueHandler(queueService *services.QueueService, obs *observibility.Observibility) *QueueHandler {
	return &QueueHandler{
		queueService: queueService,
		obs:          obs,
	}
}

type CreateQueueRequest struct {
	Name        string `json:"name" binding:"required"`
	Priority    int    `json:"priority"`
	Concurrency int    `json:"concurrency"`
}

type UpdateQueueRequest struct {
	Name        *string `json:"name"`
	Priority    *int    `json:"priority"`
	Concurrency *int    `json:"concurrency"`
}

func (h *QueueHandler) CreateQueueHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "QueueHandler.CreateQueueHandler")
	defer span.End()

	environmentId := c.Param("environmentId")
	if environmentId == "" {
		span.SetStatus(codes.Error, "Missing environment ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Environment ID is required", false, nil)
		return
	}

	var req CreateQueueRequest
	if !utils.ParseAndValidate(&req, c.Request.Body, "Failed to create queue", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	input := services.CreateQueueInput{
		Name:          req.Name,
		Priority:      req.Priority,
		Concurrency:   req.Concurrency,
		EnvironmentId: environmentId,
	}

	queue, err := h.queueService.CreateQueue(ctx, input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to create queue", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusCreated, "Queue created successfully", true, queue)
}

func (h *QueueHandler) GetQueueHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "QueueHandler.GetQueueHandler")
	defer span.End()

	queueId := c.Param("queueId")
	if queueId == "" {
		span.SetStatus(codes.Error, "Missing queue ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Queue ID is required", false, nil)
		return
	}

	queue, err := h.queueService.GetQueueById(ctx, queueId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get queue", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Queue retrieved successfully", true, queue)
}

func (h *QueueHandler) ListQueuesHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "QueueHandler.ListQueuesHandler")
	defer span.End()

	environmentId := c.Param("environmentId")
	if environmentId == "" {
		span.SetStatus(codes.Error, "Missing environment ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Environment ID is required", false, nil)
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

	result, err := h.queueService.GetQueuesByEnvironmentId(ctx, environmentId, page, limit)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list queues", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Queues listed successfully", true, result)
}

func (h *QueueHandler) UpdateQueueHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "QueueHandler.UpdateQueueHandler")
	defer span.End()

	queueId := c.Param("queueId")
	if queueId == "" {
		span.SetStatus(codes.Error, "Missing queue ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Queue ID is required", false, nil)
		return
	}

	var req UpdateQueueRequest
	if !utils.ParseAndValidate(&req, c.Request.Body, "Failed to update queue", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	input := services.UpdateQueueInput{
		Id:          queueId,
		Name:        req.Name,
		Priority:    req.Priority,
		Concurrency: req.Concurrency,
	}

	queue, err := h.queueService.UpdateQueue(ctx, input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to update queue", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Queue updated successfully", true, queue)
}

func (h *QueueHandler) DeleteQueueHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "QueueHandler.DeleteQueueHandler")
	defer span.End()

	queueId := c.Param("queueId")
	if queueId == "" {
		span.SetStatus(codes.Error, "Missing queue ID")
		utils.ErrorCreator(c, int(errors.BadRequest), "Queue ID is required", false, nil)
		return
	}

	err := h.queueService.DeleteQueue(ctx, queueId)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to delete queue", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	utils.ResponseCreator(c, http.StatusOK, "Queue deleted successfully", true, nil)
}
