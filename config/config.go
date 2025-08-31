package config

import (
	"flag"
	"os"
)

type Config struct {
	Server Server
}

type Server struct {
	Address string
}

func New() (*Config, error) {
	var address string

	addr := os.Getenv("ADDRESS")
	addrFlag := flag.String("a", "localhost:8080", "The address to listen on for HTTP requests.")

	flag.Parse()

	if addr == "" {
		address = *addrFlag
	} else {
		address = addr
	}

	return &Config{
		Server: Server{
			Address: address,
		},
	}, nil
}
