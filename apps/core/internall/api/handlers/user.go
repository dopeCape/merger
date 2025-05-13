package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/middlewares"
	utils "github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

type UserCheckSchema struct {
	Email string `json:"email" validate:"required,email"`
	Id    string `json:"id" validate:"required"`
}
type UserSigninSchema struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
type UserSignupSchema struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name" validate:"required"`
}
type UserHandler struct {
	userService *services.UserService
	authService auth.Authentication
	obs         *observibility.Observibility
}

func NewUserHandler(userService *services.UserService, obs *observibility.Observibility, authService auth.Authentication) *UserHandler {
	return &UserHandler{
		userService: userService,
		obs:         obs,
		authService: authService,
	}
}

func (u *UserHandler) UserSigninHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := u.obs.Tracing.StartSpan(ctx, "UserSigninHandler")
	defer span.End()

	var body UserSigninSchema
	if !utils.ParseAndValidate(&body, c.Request.Body, "Failed to sign in user", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	providerOpts := map[string]string{
		"email":    body.Email,
		"password": body.Password,
	}

	token, err := u.authService.Signin(ctx, "local", providerOpts)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to sign in user", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}

	c.SetCookie(
		"JWT",
		token,
		86400,
		"/",
		"",
		false,
		true,
	)

	c.SetSameSite(http.SameSiteLaxMode)

	utils.ResponseCreator(c, 200, "User signed in successfully", true, nil)
}

func (u *UserHandler) UserSignupHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := u.obs.Tracing.StartSpan(ctx, "UserSignupHandler")
	defer span.End()

	var body UserSignupSchema
	if !utils.ParseAndValidate(&body, c.Request.Body, "Failed to sign up user", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}

	salt := generateSalt()

	providerOpts := map[string]string{
		"email":    body.Email,
		"password": body.Password,
		"name":     body.Name,
		"salt":     salt,
	}

	token, err := u.authService.Signup(ctx, "local", providerOpts)
	if err != nil {
		if appErr, ok := err.(errors.AppError); ok {
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		} else {
			appErr := errors.NewAppError(errors.InternalServerError, "Failed to sign up user", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			utils.ErrorCreator(c, int(appErr.Status), appErr.Message, false, appErr.Err)
		}
		return
	}
	c.SetCookie(
		"JWT",
		token,
		86400,
		"/",
		"",
		false,
		true,
	)
	c.SetSameSite(http.SameSiteLaxMode)
	utils.ResponseCreator(c, 201, "User signed up successfully", true, gin.H{"token": token})
}

func (u *UserHandler) HandleMe(c *gin.Context) {
	user, authenticated := middlewares.GetUser(c)
	if !authenticated {
		utils.ErrorCreator(c, 401, "Unauthorized", false, nil)
		return
	}
	utils.ResponseCreator(c, 200, "Got user details", true, user)
}

// TODO:: move to utils.
func generateSalt() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return time.Now().Format(time.RFC3339Nano)
	}
	return hex.EncodeToString(buf)
}

func (u *UserHandler) UserCheckHandler(c *gin.Context) {
	ctx := c.Request.Context()
	ctx, span := u.obs.Tracing.StartSpan(ctx, "UserCheckHandler")
	defer span.End()
	var body UserCheckSchema
	if !utils.ParseAndValidate(&body, c.Request.Body, "Failed to check user status", c) {
		span.SetStatus(codes.Error, "Failed to validate request")
		return
	}
	user := entity.User{
		Email: body.Email,
		Id:    body.Id,
	}
	status, err := u.userService.IsUserComplete(ctx, &user)
	if err != nil {
		userCheckError := err.(errors.AppError)
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, userCheckError.Message)
		utils.ErrorCreator(c, int(userCheckError.Status), userCheckError.Message, false, userCheckError.Err)
		return
	}
	utils.ResponseCreator(c, 200, "User status", status, nil)
}
