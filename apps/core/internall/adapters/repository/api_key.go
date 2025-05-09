package repository

import (
	"context"
	"errors"
	"time"

	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"go.opentelemetry.io/otel/codes"
	"gorm.io/gorm"
)

func (r *Repository) CreateAPIKey(ctx context.Context, apiKey *entity.APIKey) (*entity.APIKey, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateAPIKey")
	defer span.End()

	if apiKey.UserId == "" || apiKey.KeyHash == "" {
		return nil, r.HandleError("api_key", "create", errors.New("invalid api key data"), observibility.Field{
			"api_key": apiKey,
		}, span)
	}

	span.SetAttributes(map[string]string{
		"user_id":  apiKey.UserId,
		"key_name": apiKey.Name,
	})

	if err := r.db.WithContext(ctx).Create(apiKey).Error; err != nil {
		return nil, r.HandleError("api_key", "create", err, observibility.Field{
			"user_id":  apiKey.UserId,
			"key_name": apiKey.Name,
		}, span)
	}

	span.SetStatus(codes.Ok, "API key created")
	r.obs.Logger.Info("created api key", observibility.Field{
		"user_id":    apiKey.UserId,
		"key_id":     apiKey.Id,
		"key_prefix": apiKey.KeyPrefix,
	})

	return apiKey, nil
}

func (r *Repository) GetAPIKeyByHash(ctx context.Context, keyHash string) (*entity.APIKey, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetAPIKeyByHash")
	defer span.End()

	span.SetAttributes(map[string]string{"key_hash": keyHash})

	var apiKey entity.APIKey
	if err := r.db.WithContext(ctx).Where("key_hash = ?", keyHash).First(&apiKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("API key not found")
		}
		return nil, r.HandleError("api_key", "get", err, observibility.Field{
			"key_hash": keyHash,
		}, span)
	}

	span.SetStatus(codes.Ok, "API key found")
	r.obs.Logger.Info("retrieved api key", observibility.Field{
		"key_id":  apiKey.Id,
		"user_id": apiKey.UserId,
	})

	return &apiKey, nil
}

func (r *Repository) GetAPIKeysByUserId(ctx context.Context, userId string) ([]*entity.APIKey, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetAPIKeysByUserId")
	defer span.End()

	span.SetAttributes(map[string]string{"user_id": userId})

	var apiKeys []*entity.APIKey
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userId).
		Where("revoked_at IS NULL").
		Order("created_at DESC").
		Find(&apiKeys).Error; err != nil {
		return nil, r.HandleError("api_keys", "list", err, observibility.Field{
			"user_id": userId,
		}, span)
	}

	span.SetStatus(codes.Ok, "API keys retrieved")
	r.obs.Logger.Info("retrieved api keys", observibility.Field{
		"user_id": userId,
		"count":   len(apiKeys),
	})

	return apiKeys, nil
}

func (r *Repository) GetAPIKeyById(ctx context.Context, keyId, userId string) (*entity.APIKey, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetAPIKeyById")
	defer span.End()

	span.SetAttributes(map[string]string{
		"key_id":  keyId,
		"user_id": userId,
	})

	var apiKey entity.APIKey
	if err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", keyId, userId).
		First(&apiKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("API key not found")
		}
		return nil, r.HandleError("api_key", "get", err, observibility.Field{
			"key_id":  keyId,
			"user_id": userId,
		}, span)
	}

	span.SetStatus(codes.Ok, "API key found")
	return &apiKey, nil
}

func (r *Repository) UpdateAPIKey(ctx context.Context, keyId string, updates map[string]interface{}) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.UpdateAPIKey")
	defer span.End()

	span.SetAttributes(map[string]string{"key_id": keyId})

	if err := r.db.WithContext(ctx).
		Model(&entity.APIKey{}).
		Where("id = ?", keyId).
		Updates(updates).Error; err != nil {
		return r.HandleError("api_key", "update", err, observibility.Field{
			"key_id":  keyId,
			"updates": updates,
		}, span)
	}

	span.SetStatus(codes.Ok, "API key updated")
	r.obs.Logger.Info("updated api key", observibility.Field{
		"key_id":  keyId,
		"updates": updates,
	})

	return nil
}

func (r *Repository) DeleteAPIKey(ctx context.Context, keyId string) error {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.DeleteAPIKey")
	defer span.End()

	span.SetAttributes(map[string]string{"key_id": keyId})

	now := time.Now()
	if err := r.db.WithContext(ctx).
		Model(&entity.APIKey{}).
		Where("id = ?", keyId).
		Update("revoked_at", now).Error; err != nil {
		return r.HandleError("api_key", "delete", err, observibility.Field{
			"key_id": keyId,
		}, span)
	}

	span.SetStatus(codes.Ok, "API key deleted")
	r.obs.Logger.Info("deleted api key", observibility.Field{
		"key_id": keyId,
	})

	return nil
}
