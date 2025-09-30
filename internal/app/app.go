// Package app инициализирует и запускает сервер GophKeeper:
// - подключение к PostgreSQL и запуск миграций goose;
// - сборка слоёв (repository → usecase → http handlers);
// - поднятие HTTP-сервера и маршрутов.
package app

import (
	"database/sql"
	"fmt"
	"github.com/SiyovushAbdulloev/gopher_keeper/config"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http"
	authHl "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/auth"
	fileHl "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/file"
	itemHl "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/item"
	syncHl "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/sync"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository/postgres/auth"
	fileRepo "github.com/SiyovushAbdulloev/gopher_keeper/internal/repository/postgres/file"
	itemRepo "github.com/SiyovushAbdulloev/gopher_keeper/internal/repository/postgres/item"
	authUc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/auth"
	fileUc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/file"
	itemUc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/item"
	syncUc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/sync"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/httpserver"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/gin-gonic/gin/binding"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"time"
)

// Main выполняет полный цикл инициализации и запуска HTTP-сервера:
//
//  1. Отключает встроенный валидатор Gin (используем собственный парсинг/easyjson).
//  2. Подключается к PostgreSQL через pgxpool.
//  3. Если указан DSN — запускает миграции goose из ./migrations.
//  4. Собирает слои: репозитории → usecase → HTTP-хендлеры.
//  5. Регистрирует маршруты (auth/items/files/sync) и запускает httpserver.
//
// В случае ошибки подключения/миграции/старта — паникует или логирует ошибку.
func Main(config *config.Config) {
	binding.Validator = nil

	db, err := postgres.New(config.Database.DSN)
	if err != nil {
		fmt.Errorf("ошибка подключения к базе данных: %v", err)
		panic(err)
	}

	if config.Database.DSN != "" {
		dbMigration, err2 := sql.Open("postgres", config.Database.DSN)
		if err2 != nil {
			fmt.Errorf("ошибка открытия базы данных: %v", err2)
			panic(err2)
		}
		defer dbMigration.Close()

		if err2 = goose.SetDialect("postgres"); err2 != nil {
			fmt.Errorf("ошибка вставки диалекта goose: %v", err2)
			panic(err2)
		}

		if err2 = goose.Up(dbMigration, "./migrations"); err2 != nil {
			fmt.Errorf("ошибка миграции goose: %v", err2)
			panic(err2)
		}
	}

	// Repositories
	authRepo := auth.New(db)
	itemRepository := itemRepo.New(db)
	fileRepository := fileRepo.New(db)

	// UseCases
	authUsecase := authUc.New(authRepo, config.JWTSecretKey, time.Duration(config.JWTExpire)*time.Second)
	itemUsecase := itemUc.New(itemRepository)
	fileUsecase := fileUc.New(fileRepository, config.MaxFileSize)
	syncUsecase := syncUc.New(itemRepository)

	// HTTP Handlers
	authHandler := authHl.New(authUsecase)
	itemHandler := itemHl.New(itemUsecase)
	fileHandler := fileHl.New(fileUsecase)
	syncHandler := syncHl.New(syncUsecase)

	// HTTP server & routes
	httpServer := httpserver.New(httpserver.WithAddress(config.Server.Address))
	http.DefineAuthRoutes(httpServer.App, authHandler)
	http.DefineItemRoutes(httpServer.App, itemHandler, config.JWTSecretKey, authRepo)
	http.DefineFileRoutes(httpServer.App, fileHandler, config.JWTSecretKey, authRepo)
	http.DefineSyncRoutes(httpServer.App, syncHandler, config.JWTSecretKey, authRepo)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.Start()
	}()

	select {
	case err := <-serverErr:
		fmt.Errorf("ошибка запуска сервера: %v", err)
	}
}
