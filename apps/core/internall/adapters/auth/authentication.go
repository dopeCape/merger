package authentication

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/dopeCape/merger/internall/adapters/services"
	custom_errors "github.com/dopeCape/merger/internall/errors"
	authentication "github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"

	obs "github.com/dopeCape/merger/internall/ports/observibility"

	a "github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/entity"
	"github.com/go-pkgz/auth/v2"
	"github.com/go-pkgz/auth/v2/avatar"
	"github.com/go-pkgz/auth/v2/token"
)

type goPkgzAuthentication struct {
	Auth         *auth.Service
	providers    map[string]string
	repository   repository.Repository
	hashProvider a.HashProvider
	obs          *obs.Observibility
	tokenService *token.Service
	handler      *http.Handler
	userService  *services.UserService
	opts         GoPkgzAuthenticationOpts
}
type GoPkgzAuthenticationOpts struct {
	// secret to be postfiexed after the site id
	JWTSecret string
	// Expiration time for token
	TokenDuration time.Duration
	// Expiration time for cookie, after which client will require to login again
	CookieDuration time.Duration
	// name of the application
	Issuer string
	// root url of the application
	RootURL string
	// determines if the password based auth should be enabled
	EnablePasswordAuth bool
}

func NewGoPkgzAuthentication(ctx context.Context, obs *obs.Observibility, repository repository.Repository, hashProvider a.HashProvider, opts GoPkgzAuthenticationOpts, userService *services.UserService) a.Authentication {
	secretReader := token.SecretFunc(func(id string) (string, error) {
		return opts.JWTSecret, nil
	})
	options := auth.Opts{
		SecretReader:   secretReader,
		TokenDuration:  opts.TokenDuration,
		CookieDuration: opts.CookieDuration,
		Issuer:         opts.Issuer,
		URL:            opts.RootURL,
		AvatarStore:    &avatar.NoOp{},
	}
	service := auth.NewService(options)
	handler, _ := service.Handlers()
	providers := make(map[string]string)
	if opts.EnablePasswordAuth {
		providers["local"] = "password"
		// service.AddDirectProvider("local", provider.CredCheckerFunc(func(user, password string) (ok bool, err error) {
		// 	authenticated, err := userService.LoginUser(ctx, user, password)
		// 	return authenticated, err
		// }))
	}
	return &goPkgzAuthentication{Auth: service, providers: providers, repository: repository, hashProvider: hashProvider, obs: obs, tokenService: token.NewService(token.Opts{
		SecretReader: secretReader,
	}), handler: &handler, userService: userService, opts: opts}
}
func (a *goPkgzAuthentication) Signup(ctx context.Context, provider string, providerOpts map[string]string) (token string, err error) {
	ctx, span := a.obs.Tracing.StartSpan(ctx, "auth.Signup")
	defer span.End()

	if provider == "local" {
		if providerOpts["email"] == "" || providerOpts["password"] == "" || providerOpts["salt"] == "" || providerOpts["name"] == "" {
			appErr := custom_errors.NewAppError(custom_errors.BadRequest, "Missing required fields", "validation_error", nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}

		existingUser, err := a.repository.GetUserByEmail(ctx, providerOpts["email"])
		if existingUser != nil {
			appErr := custom_errors.NewAppError(custom_errors.BadRequest, "User already exists", "duplicate_user", nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}
		if err != nil {
			appErr := custom_errors.NewAppError(custom_errors.InternalServerError, "Error checking existing user", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}

		hash, err := a.hashProvider.GenerateHash([]byte(providerOpts["password"]), []byte(providerOpts["salt"]))
		if err != nil {
			appErr := custom_errors.NewAppError(custom_errors.InternalServerError, "Failed to hash password", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}

		user := entity.User{
			Id:        uuid.New().String(),
			Email:     providerOpts["email"],
			Password:  hash.Hash,
			Salt:      hash.Salt,
			Name:      providerOpts["name"],
			CreatedAt: time.Now(),
		}

		createdUser, err := a.repository.CreateUser(ctx, &user)
		if err != nil {
			appErr := custom_errors.NewAppError(custom_errors.InternalServerError, "Failed to create user", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}

		token, err := a.generateAuthToken(createdUser)
		if err != nil {
			appErr := custom_errors.NewAppError(custom_errors.InternalServerError, "Failed to signup", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}
		return token, nil
	}

	appErr := custom_errors.NewAppError(custom_errors.BadRequest, "Provider not configured", "invalid_provider", nil)
	span.RecordError(appErr, nil)
	span.SetStatus(codes.Error, appErr.Message)
	return "", appErr
}

func (a *goPkgzAuthentication) Signin(ctx context.Context, provider string, providerOpts map[string]string) (string, error) {
	ctx, span := a.obs.Tracing.StartSpan(ctx, "auth.Signin")
	defer span.End()

	if provider == "local" {
		user, _ := a.userService.LoginUser(ctx, providerOpts["email"], providerOpts["password"])
		token, err := a.generateCustomToken(user)
		if err != nil {
			appErr := custom_errors.NewAppError(custom_errors.InternalServerError, "Failed to generate token", err.Error(), nil)
			span.RecordError(appErr, nil)
			span.SetStatus(codes.Error, appErr.Message)
			return "", appErr
		}
		return token, nil
	}
	appErr := custom_errors.NewAppError(custom_errors.BadRequest, "Provider not configured", "invalid_provider", nil)
	span.RecordError(appErr, nil)
	span.SetStatus(codes.Error, appErr.Message)
	return "", appErr
}

func (a *goPkgzAuthentication) generateCustomToken(user *entity.User) (string, error) {
	tokenID := uuid.New().String()
	claims := token.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    a.opts.Issuer,
			Audience:  jwt.ClaimStrings{"user"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.opts.TokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        tokenID,
		},
		User: &token.User{
			ID:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		},
	}
	tkn, err := a.tokenService.Token(claims)
	if err != nil {
		return "", err
	}
	return tkn, nil
}

func (a *goPkgzAuthentication) generateAuthToken(user *entity.User) (string, error) {
	tokenID := uuid.New().String()

	claims := token.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    a.opts.Issuer,
			Audience:  jwt.ClaimStrings{"user"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.opts.TokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        tokenID,
		},
		User: &token.User{
			ID:    user.Id,
			Email: user.Email,
			Name:  user.Name,
		},
	}

	tkn, err := a.tokenService.Token(claims)
	if err != nil {
		return "", err
	}
	return tkn, nil
}

func (a *goPkgzAuthentication) ValidateToken(tokenString string) (*authentication.AuthenticatedUser, error) {
	claims, err := a.tokenService.Parse(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.User == nil {
		return nil, fmt.Errorf("user information not found in token")
	}

	user := &authentication.AuthenticatedUser{
		ID:      claims.User.ID,
		Name:    claims.User.Name,
		Email:   claims.User.Name,
		Picture: claims.User.Picture,
	}

	return user, nil
}

func (auth *goPkgzAuthentication) ListProviders() []a.Provider {
	providers := make([]a.Provider, 0)
	for key, value := range auth.providers {
		providers = append(providers, a.Provider{Name: key, URL: value})
	}
	return providers
}

func (a *goPkgzAuthentication) AuthHandler() *http.Handler {
	return a.handler
}
