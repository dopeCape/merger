package services

import (
	"context"
	"errors"
	"fmt"

	app_errors "github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	obs "github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/dopeCape/merger/internall/ports/repository"
	"go.opentelemetry.io/otel/codes"
)

type IUserService interface {
	IsUserComplete(ctx context.Context, user *entity.User) (bool, error)
	UpdateUserData()
}

type UserService struct {
	obs          *obs.Observibility
	repo         repository.Repository
	hashProvider auth.HashProvider
}

func NewUserService(obs *observibility.Observibility, repo repository.Repository, hashProvider auth.HashProvider) *UserService {
	return &UserService{
		obs:          obs,
		repo:         repo,
		hashProvider: hashProvider,
	}
}

func (s *UserService) LoginUser(ctx context.Context, email, password string) (*entity.User, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "UserService.LoginUser")
	defer span.End()
	if email == "" || password == "" {
		return nil, s.handleError(span, app_errors.BadRequest, errors.New("email and password cannot be empty"), "Invalid input: missing email or password", obs.Field{})
	}

	span.SetAttributes(map[string]string{
		"email": email,
	})

	s.obs.Logger.Debug("Logging in user", obs.Field{
		"email": email,
	})

	userFromDb, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get user from database: %w", err),
			"Failed to login user", obs.Field{
				"email": email,
			})
	}
	if userFromDb == nil {
		return nil, s.handleError(span, app_errors.NotFound, errors.New("user not found"), "User not found", obs.Field{
			"email": email,
		})
	}
	span.SetAttributes(map[string]string{
		"user_id": userFromDb.Id,
	})

	err = s.hashProvider.CompareHash([]byte(userFromDb.Password), []byte(userFromDb.Salt), []byte(password))
	if err != nil {
		return nil, s.handleError(span, app_errors.Unauthorized, errors.New("invalid password"), "Invalid password", obs.Field{
			"email": email,
		})
	}
	return userFromDb, nil
}
func (s *UserService) IsUserComplete(ctx context.Context, user *entity.User) (bool, error) {
	ctx, span := s.obs.Tracing.StartSpan(ctx, "UserService.IsUserComplete")
	defer span.End()

	if user == nil {
		return false, s.handleError(span, app_errors.BadRequest, errors.New("user cannot be nil"), "Invalid input: nil user", obs.Field{})
	}

	if user.Id == "" || user.Email == "" {
		return false, s.handleError(span, app_errors.BadRequest, errors.New("user must have ID and email"), "Invalid input: missing user ID or email", obs.Field{
			"user_id": user.Id,
		})
	}

	span.SetAttributes(map[string]string{
		"user_id": user.Id,
	})

	s.obs.Logger.Debug("Checking if user data is complete", obs.Field{
		"user_id": user.Id,
	})

	userFromDb, err := s.repo.GetUserByEmail(ctx, user.Email)
	if err != nil {
		return false, s.handleError(span, app_errors.InternalServerError, fmt.Errorf("Failed to get user from database: %w", err),
			"Failed to check user completeness", obs.Field{
				"user_id": user.Id,
			})
	}
	if userFromDb == nil {
		return false, s.handleError(span, app_errors.NotFound, errors.New("user not found"), "User not found", obs.Field{
			"user_id": user.Id,
		})
	}
	isComplete := userFromDb.Name != ""
	if isComplete {
		span.SetStatus(codes.Ok, "User profile is complete")
		s.obs.Logger.Info("User profile is complete", obs.Field{
			"user_id": user.Id,
		})
	} else {
		span.SetStatus(codes.Ok, "User profile is incomplete")
		s.obs.Logger.Info("User profile is incomplete", obs.Field{
			"user_id": user.Id,
		})
	}

	return isComplete, nil
}

func (s *UserService) UpdateUserData() {
}

func (s *UserService) handleError(span obs.Span, status app_errors.Status, err error, description string, fields obs.Field) error {
	span.SetStatus(codes.Error, description)
	span.RecordError(err, nil)

	if fields == nil {
		fields = obs.Field{}
	}
	fields["error"] = err.Error()
	s.obs.Logger.Debug(description, fields)
	return app_errors.NewAppError(status, description, err.Error(), fields)
}
