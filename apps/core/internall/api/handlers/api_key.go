package handlers

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type APIKeyHandler struct {
	apiKeyService *services.APIKeyService
	obs           *observibility.Observibility
}

func NewAPIKeyHandler(apiKeyService *services.APIKeyService, obs *observibility.Observibility) *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: apiKeyService,
		obs:           obs,
	}
}

func (h *APIKeyHandler) CreateAPIKey(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "APIKeyHandler.CreateAPIKey")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	var input entity.CreateAPIKeyInput
	if !utils.ParseAndValidate(&input, c.Request.Body, "Failed to create API key", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	apiKey, err := h.apiKeyService.GenerateAPIKey(ctx, user.ID, &input)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to create API key", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "API key created successfully")
	utils.ResponseCreator(c, 201, "API key created successfully", true, apiKey)
}

func (h *APIKeyHandler) ListAPIKeys(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "APIKeyHandler.ListAPIKeys")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	apiKeys, err := h.apiKeyService.ListAPIKeys(ctx, user.ID)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to list API keys", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "API keys listed successfully")
	utils.ResponseCreator(c, 200, "API keys retrieved successfully", true, apiKeys)
}

func (h *APIKeyHandler) RevokeAPIKey(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "APIKeyHandler.RevokeAPIKey")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	// Get API key ID from URL params
	keyId := c.Param("id")
	if keyId == "" {
		span.SetStatus(codes.Error, "API key ID is required")
		utils.ErrorCreator(c, 400, "API key ID is required", false, nil)
		return
	}

	err := h.apiKeyService.RevokeAPIKey(ctx, keyId, user.ID)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to revoke API key", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "API key revoked successfully")
	utils.ResponseCreator(c, 200, "API key revoked successfully", true, nil)
}

func (h *APIKeyHandler) GetAPIKeyDetails(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := h.obs.Tracing.StartSpan(ctx, "APIKeyHandler.GetAPIKeyDetails")
	defer span.End()

	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		span.SetStatus(codes.Error, "User not authenticated")
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}

	keyId := c.Param("id")
	if keyId == "" {
		span.SetStatus(codes.Error, "API key ID is required")
		utils.ErrorCreator(c, 400, "API key ID is required", false, nil)
		return
	}

	apiKey, err := h.apiKeyService.GetAPIKeyDetails(ctx, keyId, user.ID)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to get API key", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	span.SetStatus(codes.Ok, "API key details retrieved successfully")
	utils.ResponseCreator(c, 200, "API key details retrieved successfully", true, apiKey)
}
