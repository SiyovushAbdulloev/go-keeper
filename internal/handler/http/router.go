package http

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/auth"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/middleware"
	"github.com/gin-gonic/gin"
)

func DefineAuthRoutes(router *gin.Engine, authHandler *auth.Handler) {
	group := router.Group("/api")
	group.Use(middleware.Guest())

	group.POST("/register", authHandler.Register)
	group.POST("/login", authHandler.Login)
}
