package http

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/auth"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/file"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/middleware"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/sync"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	"github.com/gin-gonic/gin"
)

func DefineAuthRoutes(router *gin.Engine, authHandler *auth.Handler) {
	group := router.Group("/api")
	group.Use(middleware.Guest())

	group.POST("/register", authHandler.Register)
	group.POST("/login", authHandler.Login)
}

func DefineItemRoutes(router *gin.Engine, itemHandler *item.Handler, secret string, repo repository.AuthRepository) {
	api := router.Group("/api")
	api.Use(middleware.Authenticate(secret, repo))
	{
		api.POST("/items", itemHandler.Create)
		api.GET("/items", itemHandler.List)
		api.GET("/items/:id", itemHandler.Get)
		api.PUT("/items/:id", itemHandler.Update)
		api.DELETE("/items/:id", itemHandler.Delete)
	}
}

func DefineFileRoutes(router *gin.Engine, fileHandler *file.Handler, secret string, repo repository.AuthRepository) {
	api := router.Group("/api")
	api.Use(middleware.Authenticate(secret, repo))
	{
		api.POST("/files", fileHandler.Upload)
		api.GET("/files/:id", fileHandler.Download)
		api.DELETE("/files/:id", fileHandler.Delete)
	}
}

func DefineSyncRoutes(router *gin.Engine, syncHandler *sync.Handler, secret string, repo repository.AuthRepository) {
	api := router.Group("/api")
	api.Use(middleware.Authenticate(secret, repo))
	{
		api.GET("/sync/pull", syncHandler.Pull)
		api.POST("/sync/push", syncHandler.Push)
	}
}
