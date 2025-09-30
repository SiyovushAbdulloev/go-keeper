// Package config предоставляет загрузку конфигурации приложения сервера GophKeeper
// из переменных окружения и флагов командной строки.
package config

import (
	"flag"
	"os"
)

// Config — корневая конфигурация приложения.
// Поля JWTExpire и MaxFileSize задаются в секундах и байтах соответственно.
type Config struct {
	Server       Server   // параметры HTTP-сервера
	Database     Database // параметры подключения к БД
	JWTSecretKey string   // секрет для подписи JWT (HS256)
	JWTExpire    int      // срок жизни JWT в секундах
	MaxFileSize  int64    // максимальный размер загружаемого файла в байтах
}

// Server описывает параметры HTTP-сервера.
type Server struct {
	Address string // адрес и порт, на которых будет слушать сервер (например "localhost:8080")
}

// Database хранит строку подключения к базе данных.
type Database struct {
	DSN string // строка подключения к PostgreSQL (например "postgres://user:pass@localhost:5432/db?sslmode=disable")
}

// New загружает конфигурацию из окружения и флагов:
//
// Переменные окружения:
//   - ADDRESS        — адрес HTTP-сервера (например "0.0.0.0:8080")
//   - DATABASE_DSN   — DSN подключения к PostgreSQL
//
// Флаги (имеют эффект, если соответствующая переменная окружения не задана):
//
//	-a string  — адрес HTTP-сервера, по умолчанию "localhost:8080"
//	-d string  — DSN PostgreSQL, по умолчанию пусто
//
// Приоритет: если переменная окружения задана, она переопределяет значение флага.
// Поля JWTSecretKey, JWTExpire и MaxFileSize выставляются значениями по умолчанию.
func New() (*Config, error) {
	var address string
	var dsn string

	addr := os.Getenv("ADDRESS")
	addrFlag := flag.String("a", "localhost:8080", "The address to listen on for HTTP requests.")

	db := os.Getenv("DATABASE_DSN")
	// пример: postgres://postgres:postgres@localhost:5432/keeper?sslmode=disable
	dbFlag := flag.String("d", "", "The dsn of postgresql.")

	flag.Parse()

	if addr == "" {
		address = *addrFlag
	} else {
		address = addr
	}

	if db == "" {
		dsn = *dbFlag
	} else {
		dsn = db
	}

	return &Config{
		Server: Server{
			Address: address,
		},
		Database: Database{
			DSN: dsn,
		},
		// Значения по умолчанию — при необходимости вынеси в ENV/флаги.
		JWTSecretKey: "secret",
		JWTExpire:    86400,            // 24 часа
		MaxFileSize:  10 * 1024 * 1024, // 10 MB
	}, nil
}
