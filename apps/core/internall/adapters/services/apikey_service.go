package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	app_errors "github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/entity"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
)

type APIKeyService struct {
	obs  *obs.Observibility
	repo repository.Repository
}

func NewAPIKeyService(obs *obs.Observibility, repo repository.Repository) *APIKeyService {
	return &APIKeyService{
		obs:  obs,
		repo: repo,
	}
}

func (s *APIKeyService) GenerateAPIKey(ctx context.Context, userId string, input *entity.CreateAPIKeyInput) (*entity.APIKeyResponse, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "APIKeyService.GenerateAPIKey")
	defer span.End()

	span.SetAttributes(map[string]string{
		"user_id": userId,
		"name":    input.Name,
	})

	fullKey, err := s.generateSecureKey()
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to generate API key: %w", err),
			"Failed to generate API key", obs.Field{
				"user_id": userId,
			})
	}

	prefix := fullKey[:8]

	keyHash := s.hashKey(fullKey)

	apiKey := &entity.APIKey{
		Name:      input.Name,
		KeyHash:   keyHash,
		KeyPrefix: prefix,
		UserId:    userId,
	}

	if input.ExpiresInDays > 0 {
		expiresAt := time.Now().Add(time.Duration(input.ExpiresInDays) * 24 * time.Hour)
		apiKey.ExpiresAt = &expiresAt
	}

	savedKey, err := s.repo.CreateAPIKey(ctx, apiKey)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to save API key: %w", err),
			"Failed to save API key", obs.Field{
				"user_id": userId,
			})
	}

	response := &entity.APIKeyResponse{
		Id:        savedKey.Id,
		Name:      savedKey.Name,
		KeyPrefix: savedKey.KeyPrefix,
		FullKey:   fmt.Sprintf("sk_live_%s", fullKey),
		ExpiresAt: savedKey.ExpiresAt,
		CreatedAt: savedKey.CreatedAt,
	}

	span.SetStatus(codes.Ok, "API key generated successfully")
	s.obs.Logger.Info("API key generated", obs.Field{
		"user_id":    userId,
		"key_id":     savedKey.Id,
		"key_prefix": savedKey.KeyPrefix,
	})

	return response, nil
}

func (s *APIKeyService) VerifyAPIKey(ctx context.Context, providedKey string) (*entity.User, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "APIKeyService.VerifyAPIKey")
	defer span.End()

	if len(providedKey) > 8 && providedKey[:8] == "sk_live_" {
		providedKey = providedKey[8:]
	}

	keyHash := s.hashKey(providedKey)

	apiKey, err := s.repo.GetAPIKeyByHash(ctx, keyHash)
	if err != nil {
		return nil, s.handleError(span, app_errors.Unauthorized, err,
			"Invalid API key", obs.Field{})
	}

	if apiKey.RevokedAt != nil {
		return nil, s.handleError(span, app_errors.Unauthorized, fmt.Errorf("API key revoked"),
			"API key has been revoked", obs.Field{
				"key_id": apiKey.Id,
			})
	}

	if apiKey.ExpiresAt != nil && time.Now().After(*apiKey.ExpiresAt) {
		return nil, s.handleError(span, app_errors.Unauthorized, fmt.Errorf("API key expired"),
			"API key has expired", obs.Field{
				"key_id": apiKey.Id,
			})
	}

	go s.updateLastUsed(context.Background(), apiKey.Id)

	user, err := s.repo.GetUserById(ctx, apiKey.UserId)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get user: %w", err),
			"Failed to get user", obs.Field{
				"user_id": apiKey.UserId,
			})
	}

	span.SetStatus(codes.Ok, "API key verified successfully")
	return user, nil
}

func (s *APIKeyService) ListAPIKeys(ctx context.Context, userId string) ([]*entity.APIKeyResponse, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "APIKeyService.ListAPIKeys")
	defer span.End()

	span.SetAttributes(map[string]string{
		"user_id": userId,
	})

	apiKeys, err := s.repo.GetAPIKeysByUserId(ctx, userId)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to list API keys: %w", err),
			"Failed to list API keys", obs.Field{
				"user_id": userId,
			})
	}

	var responses []*entity.APIKeyResponse
	for _, key := range apiKeys {
		responses = append(responses, &entity.APIKeyResponse{
			Id:         key.Id,
			Name:       key.Name,
			KeyPrefix:  key.KeyPrefix,
			ExpiresAt:  key.ExpiresAt,
			CreatedAt:  key.CreatedAt,
			LastUsedAt: key.LastUsedAt,
		})
	}

	span.SetStatus(codes.Ok, "API keys listed successfully")
	return responses, nil
}

func (s *APIKeyService) RevokeAPIKey(ctx context.Context, keyId, userId string) error {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "APIKeyService.RevokeAPIKey")
	defer span.End()

	span.SetAttributes(map[string]string{
		"key_id":  keyId,
		"user_id": userId,
	})

	now := time.Now()
	err := s.repo.UpdateAPIKey(ctx, keyId, map[string]interface{}{
		"revoked_at": now,
	})

	if err != nil {
		return s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to revoke API key: %w", err),
			"Failed to revoke API key", obs.Field{
				"key_id":  keyId,
				"user_id": userId,
			})
	}

	span.SetStatus(codes.Ok, "API key revoked successfully")
	s.obs.Logger.Info("API key revoked", obs.Field{
		"key_id":  keyId,
		"user_id": userId,
	})

	return nil
}
func (s *APIKeyService) GetAPIKeyDetails(ctx context.Context, keyId, userId string) (*entity.APIKeyResponse, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "APIKeyService.GetAPIKeyDetails")
	defer span.End()

	span.SetAttributes(map[string]string{
		"key_id":  keyId,
		"user_id": userId,
	})

	s.obs.Logger.Debug("Getting API key details", obs.Field{
		"key_id":  keyId,
		"user_id": userId,
	})

	apiKey, err := s.repo.GetAPIKeyById(ctx, keyId, userId)
	if err != nil {
		return nil, s.handleError(span, app_errors.NotFound, fmt.Errorf("Failed to get API key: %w", err),
			"API key not found", obs.Field{
				"key_id":  keyId,
				"user_id": userId,
			})
	}

	response := &entity.APIKeyResponse{
		Id:         apiKey.Id,
		Name:       apiKey.Name,
		KeyPrefix:  apiKey.KeyPrefix,
		ExpiresAt:  apiKey.ExpiresAt,
		CreatedAt:  apiKey.CreatedAt,
		LastUsedAt: apiKey.LastUsedAt,
	}

	span.SetStatus(codes.Ok, "API key details retrieved successfully")
	s.obs.Logger.Info("API key details retrieved", obs.Field{
		"key_id":  keyId,
		"user_id": userId,
	})

	return response, nil
}

func (s *APIKeyService) generateSecureKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

func (s *APIKeyService) hashKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", hash)
}

func (s *APIKeyService) updateLastUsed(ctx context.Context, keyId string) {
	now := time.Now()
	_ = s.repo.UpdateAPIKey(ctx, keyId, map[string]interface{}{
		"last_used_at": now,
	})
}

func (s *APIKeyService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
