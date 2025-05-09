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

func (r *Repository) GetUserById(ctx context.Context, id string) (*entity.User, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetUserById")
	defer span.End()
	span.SetAttributes(map[string]string{"user_id": id})
	var user entity.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, r.HandleError("user", "get", err, observibility.Field{
			"user_id": id,
		}, span)
	}
	span.SetStatus(codes.Ok, "User found")
	r.obs.Logger.Info("retrieved user", observibility.Field{
		"user_id": user.Id,
		"email":   user.Email,
	})
	return &user, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetUserByEmail")
	defer span.End()
	span.SetAttributes(map[string]string{"email": email})
	var user entity.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).Limit(1).Find(&user).Error; err != nil {
		return nil, r.HandleError("user", "get", err, observibility.Field{
			"email": email,
		}, span)
	}
	if user.Id == "" {
		r.obs.Logger.Debug("user not found", observibility.Field{
			"email": email,
		})
		return nil, nil
	}
	span.SetStatus(codes.Ok, "User found")
	r.obs.Logger.Info("retrieved user", observibility.Field{
		"user_id": user.Id,
		"email":   user.Email,
	})
	return &user, nil
}

func (r *Repository) GetUsers(ctx context.Context, filter repo.UserFilter, opts repo.QueryOpts) (repo.PaginatedResult[*entity.User], error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.GetUsers")
	defer span.End()
	if opts.Page < 1 {
		opts.Page = 1
	}
	if opts.Limit < 1 || opts.Limit > 100 {
		opts.Limit = 20
	}
	span.SetAttributes(map[string]string{
		"page":             strconv.Itoa(opts.Page),
		"limit":            strconv.Itoa(opts.Limit),
		"has_name_filter":  strconv.FormatBool(filter.Name != ""),
		"has_email_filter": strconv.FormatBool(filter.Email != ""),
	})
	baseQuery := r.db.WithContext(ctx).Model(&entity.User{})
	if filter.Name != "" || filter.Email != "" {
		baseQuery = baseQuery.Where("name = ?", filter.Name).Or("email = ?", filter.Email)
	}
	var totalCount int64
	countQuery := baseQuery.Session(&gorm.Session{})
	if err := countQuery.Count(&totalCount).Error; err != nil {
		err = r.HandleError("users", "count", err, observibility.Field{
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.User]{}, err
	}

	var users []*entity.User
	if err := baseQuery.Limit(opts.Limit).Offset((opts.Page - 1) * opts.Limit).Find(&users).Error; err != nil {
		err = r.HandleError("users", "list", err, observibility.Field{
			"page":   opts.Page,
			"limit":  opts.Limit,
			"filter": filter,
		}, span)
		return repo.PaginatedResult[*entity.User]{}, err
	}
	totalPages := int(math.Ceil(float64(totalCount) / float64(opts.Limit)))
	span.SetStatus(codes.Ok, "Users list operation completed")
	r.obs.Logger.Info("retrieved users", observibility.Field{
		"page":  opts.Page,
		"limit": opts.Limit,
		"count": len(users),
		"total": totalCount,
	})

	return repo.PaginatedResult[*entity.User]{
		Items:      users,
		TotalCount: int(totalCount),
		TotalPages: totalPages,
		Page:       opts.Page,
		Limit:      opts.Limit,
	}, nil
}

func (r *Repository) CreateUser(ctx context.Context, user *entity.User) (*entity.User, error) {
	ctx, span := r.obs.Tracing.StartSpan(ctx, "Repository.CreateUser")
	defer span.End()
	if user.Id == "" || user.Email == "" {
		return nil, r.HandleError("user", "create", errors.New("invalid user data"), observibility.Field{
			"user": user,
		}, span)
	}
	span.SetAttributes(map[string]string{
		"email": user.Email,
		"id":    user.Id,
	})
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		err = r.HandleError("user", "create", err, observibility.Field{
			"user_id": user.Id,
			"email":   user.Email,
			"name":    user.Name,
		}, span)
		return nil, err
	}
	span.SetStatus(codes.Ok, "User created")
	r.obs.Logger.Info("created user", observibility.Field{
		"user_id": user.Id,
		"email":   user.Email,
	})
	return user, nil
}
