package app

import (
	"database/sql"
	"fmt"
	"github.com/SiyovushAbdulloev/gopher_keeper/config"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http"
	authHl "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/auth"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository/postgres/auth"
	authUc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/auth"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/httpserver"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/gin-gonic/gin/binding"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"time"
)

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

	authRepo := auth.New(db)
	authUsecase := authUc.New(authRepo, config.JWTSecretKey, time.Duration(config.JWTExpire)*time.Second)
	authHandler := authHl.New(authUsecase)

	httpServer := httpserver.New(httpserver.WithAddress(config.Server.Address))
	http.DefineAuthRoutes(httpServer.App, authHandler)
	serverErr := make(chan error, 1)

	go func() {
		serverErr <- httpServer.Start()
	}()

	select {
	case err := <-serverErr:
		fmt.Errorf("ошибка запуска сервера: %v", err)
	}
}
