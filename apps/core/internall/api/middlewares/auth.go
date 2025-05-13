package middlewares

import (
	"fmt"
	"strings"

	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/utils"
	"github.com/dopeCape/merger/internall/errors"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/codes"
)

func JWTOnlyMiddleware(authService auth.Authentication, obs *observibility.Observibility) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ctx, span := obs.Tracing.StartSpan(ctx, "JWTOnlyMiddleware")
		defer span.End()

		var tokenString string

		cookie, err := c.Cookie("JWT")
		if err == nil && cookie != "" {
			tokenString = cookie
		}

		if tokenString == "" {
			auth := c.GetHeader("Authorization")
			if auth != "" && strings.HasPrefix(auth, "Bearer ") {
				tokenString = strings.TrimPrefix(auth, "Bearer ")
			}
		}

		if tokenString == "" {
			span.SetStatus(codes.Error, "No JWT token provided")
			authError := errors.NewAppError(
				errors.Unauthenticated,
				"Authentication required",
				"no_token_provided",
				nil,
			)
			utils.ResponseCreator(c, int(authError.Status), authError.Message, false, authError.Err)
			c.Abort()
			return
		}

		authenticatedUser, err := authService.ValidateToken(tokenString)
		if err != nil {
			span.RecordError(err, nil)
			span.SetStatus(codes.Error, "Invalid JWT token")
			authError := errors.NewAppError(
				errors.Unauthenticated,
				"Invalid authentication token",
				err.Error(),
				nil,
			)
			utils.ResponseCreator(c, int(authError.Status), authError.Message, false, err.Error())
			c.Abort()
			return
		}

		c.Set("user", authenticatedUser)
		c.Set("userID", authenticatedUser.ID)
		c.Set("userEmail", authenticatedUser.Email)
		c.Set("auth_type", "jwt")
		c.Request = c.Request.WithContext(ctx)

		span.SetStatus(codes.Ok, "JWT authentication successful")
		c.Next()
	}
}

func APIKeyOnlyMiddleware(apiKeyService *services.APIKeyService, obs *observibility.Observibility) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ctx, span := obs.Tracing.StartSpan(ctx, "APIKeyOnlyMiddleware")
		defer span.End()

		var apiKey string

		apiKey = c.GetHeader("X-API-Key")

		if apiKey == "" {
			auth := c.GetHeader("Authorization")
			if auth != "" && strings.HasPrefix(auth, "Bearer ") {
				token := strings.TrimPrefix(auth, "Bearer ")
				if strings.HasPrefix(token, "sk_live_") || strings.HasPrefix(token, "sk_test_") {
					apiKey = token
				}
			}
		}

		if apiKey == "" {
			span.SetStatus(codes.Error, "No API key provided")
			authError := errors.NewAppError(
				errors.Unauthenticated,
				"API key required",
				"no_api_key_provided",
				nil,
			)
			utils.ResponseCreator(c, int(authError.Status), authError.Message, false, authError.Err)
			c.Abort()
			return
		}

		user, err := apiKeyService.VerifyAPIKey(ctx, apiKey)
		if err != nil {
			span.RecordError(err, nil)
			span.SetStatus(codes.Error, "Invalid API key")
			var authError errors.AppError
			if appErr, ok := err.(errors.AppError); ok {
				authError = appErr
			} else {
				authError = errors.NewAppError(
					errors.Unauthenticated,
					"Invalid API key",
					err.Error(),
					nil,
				)
			}
			utils.ResponseCreator(c, int(authError.Status), authError.Message, false, authError.Err)
			c.Abort()
			return
		}
		fmt.Print(user.Id)

		authenticatedUser := &auth.AuthenticatedUser{
			ID:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		}

		c.Set("user", authenticatedUser)
		c.Set("userID", authenticatedUser.ID)
		c.Set("userEmail", authenticatedUser.Email)
		c.Set("auth_type", "api_key")
		c.Request = c.Request.WithContext(ctx)

		span.SetStatus(codes.Ok, "API key authentication successful")
		c.Next()
	}
}

func CombinedAuthMiddleware(authService auth.Authentication, apiKeyService *services.APIKeyService, obs *observibility.Observibility) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ctx, span := obs.Tracing.StartSpan(ctx, "CombinedAuthMiddleware")
		defer span.End()

		if user, success := tryAPIKeyAuth(c, apiKeyService, obs); success {
			fmt.Println(user)
			c.Set("user", user)
			c.Set("userID", user.ID)
			c.Set("userEmail", user.Email)
			c.Set("auth_type", "api_key")
			c.Request = c.Request.WithContext(ctx)
			span.SetStatus(codes.Ok, "API key authentication successful")
			c.Next()
			return
		}

		if user, success := tryJWTAuth(c, authService, obs); success {
			fmt.Println(user)
			c.Set("user", user)
			c.Set("userID", user.ID)
			c.Set("userEmail", user.Email)
			c.Set("auth_type", "jwt")
			c.Request = c.Request.WithContext(ctx)
			span.SetStatus(codes.Ok, "JWT authentication successful")
			c.Next()
			return
		}

		span.SetStatus(codes.Error, "Authentication failed")
		authError := errors.NewAppError(
			errors.Unauthenticated,
			"Authentication required",
			"no_valid_authentication",
			nil,
		)
		utils.ResponseCreator(c, int(authError.Status), authError.Message, false, authError.Err)
		c.Abort()
	}
}

func tryJWTAuth(c *gin.Context, authService auth.Authentication, obs *observibility.Observibility) (*auth.AuthenticatedUser, bool) {
	ctx := c.Request.Context()
	ctx, span := obs.Tracing.StartSpan(ctx, "tryJWTAuth")
	defer span.End()

	var tokenString string

	cookie, err := c.Cookie("JWT")
	if err == nil && cookie != "" {
		tokenString = cookie
	}

	if tokenString == "" {
		auth := c.GetHeader("Authorization")
		if auth != "" && strings.HasPrefix(auth, "Bearer ") {
			token := strings.TrimPrefix(auth, "Bearer ")
			if !strings.HasPrefix(token, "sk_live_") && !strings.HasPrefix(token, "sk_test_") {
				tokenString = token
			}
		}
	}

	if tokenString == "" {
		span.SetStatus(codes.Error, "No JWT token found")
		return nil, false
	}

	user, err := authService.ValidateToken(tokenString)
	if err != nil {
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, "JWT validation failed")
		return nil, false
	}

	span.SetStatus(codes.Ok, "JWT authenticated")
	return user, true
}

func tryAPIKeyAuth(c *gin.Context, apiKeyService *services.APIKeyService, obs *observibility.Observibility) (*auth.AuthenticatedUser, bool) {
	ctx := c.Request.Context()
	ctx, span := obs.Tracing.StartSpan(ctx, "tryAPIKeyAuth")
	defer span.End()

	var apiKey string

	apiKey = c.GetHeader("X-API-Key")

	if apiKey == "" {
		auth := c.GetHeader("Authorization")
		if auth != "" && strings.HasPrefix(auth, "Bearer ") {
			token := strings.TrimPrefix(auth, "Bearer ")
			if strings.HasPrefix(token, "sk_live_") || strings.HasPrefix(token, "sk_test_") {
				apiKey = token
			}
		}
	}

	if apiKey == "" {
		span.SetStatus(codes.Error, "No API key found")
		return nil, false
	}

	user, err := apiKeyService.VerifyAPIKey(ctx, apiKey)
	if err != nil {
		span.RecordError(err, nil)
		span.SetStatus(codes.Error, "API key verification failed")
		return nil, false
	}

	authenticatedUser := &auth.AuthenticatedUser{
		ID:    user.Id,
		Email: user.Email,
		Name:  user.Name,
	}

	span.SetStatus(codes.Ok, "API key authenticated")
	return authenticatedUser, true
}

func GetUser(c *gin.Context) (*auth.AuthenticatedUser, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}
	authUser, ok := user.(*auth.AuthenticatedUser)
	if !ok {
		return nil, false
	}
	return authUser, true
}

func GetAuthType(c *gin.Context) (string, bool) {
	authType, exists := c.Get("auth_type")
	if !exists {
		return "", false
	}
	authTypeStr, ok := authType.(string)
	if !ok {
		return "", false
	}
	return authTypeStr, true
}
