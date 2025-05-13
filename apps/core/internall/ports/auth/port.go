package auth

import (
	"context"
	"net/http"
)

type Provider struct {
	Name string
	URL  string
}

type AuthenticatedUser struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
}
type Authentication interface {
	Signin(ctx context.Context, provider string, providerOpts map[string]string) (string, error)
	Signup(ctx context.Context, provider string, providerOpts map[string]string) (string, error)
	ListProviders() []Provider
	AuthHandler() *http.Handler
	ValidateToken(tokenString string) (*AuthenticatedUser, error)
}

type HashSalt struct {
	Hash string
	Salt string
}
type HashProvider interface {
	GenerateHash(content, salt []byte) (*HashSalt, error)
	CompareHash(hash, salt, password []byte) error
}
