package config

import (
	"flag"
	"os"
)

type Config struct {
	Server       Server
	Database     Database
	JWTSecretKey string
	JWTExpire    int //seconds
}

type Server struct {
	Address string
}

type Database struct {
	DSN string
}

func New() (*Config, error) {
	var address string
	var dsn string

	addr := os.Getenv("ADDRESS")
	addrFlag := flag.String("a", "localhost:8080", "The address to listen on for HTTP requests.")

	db := os.Getenv("DATABASE_DSN")
	//postgres://postgres:postgres@localhost:5432/metrics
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
		JWTSecretKey: "secret",
		JWTExpire:    86400,
	}, nil
}
