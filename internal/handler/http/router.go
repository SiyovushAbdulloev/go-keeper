// Package http содержит регистрацию HTTP-маршрутов (роутинг) для сервера GophKeeper.
// Здесь связываются хендлеры с соответствующими путями и middleware.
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

// DefineAuthRoutes регистрирует маршруты аутентификации/авторизации:
//
//	POST /api/register
//	POST /api/login
//
// На группу навешивается middleware.Guest(), запрещающая доступ уже аутентифицированным пользователям.
func DefineAuthRoutes(router *gin.Engine, authHandler *auth.Handler) {
	group := router.Group("/api")
	group.Use(middleware.Guest())

	group.POST("/register", authHandler.Register)
	group.POST("/login", authHandler.Login)
}

// DefineItemRoutes регистрирует защищённые маршруты управления элементами хранилища:
//
//	POST   /api/items        — создание
//	GET    /api/items        — список
//	GET    /api/items/:id    — получение по ID
//	PUT    /api/items/:id    — обновление
//	DELETE /api/items/:id    — удаление (soft-delete)
//
// Доступ защищён middleware.Authenticate(secret, repo).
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

// DefineFileRoutes регистрирует защищённые маршруты работы с файлами:
//
//	POST   /api/files        — загрузка (multipart)
//	GET    /api/files/:id    — скачивание
//	DELETE /api/files/:id    — удаление
//
// Доступ защищён middleware.Authenticate(secret, repo).
func DefineFileRoutes(router *gin.Engine, fileHandler *file.Handler, secret string, repo repository.AuthRepository) {
	api := router.Group("/api")
	api.Use(middleware.Authenticate(secret, repo))
	{
		api.POST("/files", fileHandler.Upload)
		api.GET("/files/:id", fileHandler.Download)
		api.DELETE("/files/:id", fileHandler.Delete)
	}
}

// DefineSyncRoutes регистрирует защищённые маршруты синхронизации:
//
//	GET  /api/sync/pull — получение дельты изменений (с момента since)
//	POST /api/sync/push — применение клиентских операций (create/update/delete)
//
// Доступ защищён middleware.Authenticate(secret, repo).
func DefineSyncRoutes(router *gin.Engine, syncHandler *sync.Handler, secret string, repo repository.AuthRepository) {
	api := router.Group("/api")
	api.Use(middleware.Authenticate(secret, repo))
	{
		api.GET("/sync/pull", syncHandler.Pull)
		api.POST("/sync/push", syncHandler.Push)
	}
}
