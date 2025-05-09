package main

import (
	"context"

	"github.com/gin-gonic/gin"

	"time"

	db "github.com/dopeCape/merger/internall/pkg/db"

	auth "github.com/dopeCape/merger/internall/adapters/auth"
	obs "github.com/dopeCape/merger/internall/adapters/observibility"
	repo "github.com/dopeCape/merger/internall/adapters/repository"

	utils "github.com/dopeCape/merger/internall/adapters/utils"
)

func main() {
	db.InitDB(db.Config{
		Host:     "localhost",
		Port:     "5432",
		User:     "user",
		Password: "123456",
		DBName:   "merger",
		SSLMode:  "disable",
	})
	dbConnection, err := db.GetDB()
	if err != nil {
		panic(err)
	}
	repository := repo.NewRepository(dbConnection)
	hash_provider := utils.NewSHA256Provider()
	authenticator := auth.NewGoPkgzAuthentication(context.Background(), obs.NewObservability(false, "192.198.172", "test"), repository, hash_provider, auth.GoPkgzAuthenticationOpts{
		JWTPostfix:         "test",
		TokenDuration:      time.Hour * 24,
		CookieDuration:     time.Hour * 1,
		Issuer:             "merger",
		RootURL:            "http://localhost:8080",
		EnablePasswordAuth: true,
	})
	handler := authenticator.AuthHandler()
	r := gin.Default()
	r.Any("/api/auth/*path", gin.WrapH(*handler))
	r.Run(":8080")
}
