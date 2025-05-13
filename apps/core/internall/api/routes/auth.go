package routes

import (
	"github.com/dopeCape/merger/internall/api/handlers"
	auth "github.com/dopeCape/merger/internall/ports/auth"
	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(r *gin.RouterGroup, authService auth.Authentication, userHandler *handlers.UserHandler) {
	handler := authService.AuthHandler()
	//TODO: intercept error and modify to respond with better error data.
	r.Any("/auth/*path", gin.WrapH(*handler))
	r.POST("/signup", userHandler.UserSignupHandler)
	r.POST("/login", userHandler.UserSigninHandler)
}
