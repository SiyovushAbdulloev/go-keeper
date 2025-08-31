package app

import (
	"fmt"
	"github.com/SiyovushAbdulloev/gopher_keeper/config"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/httpserver"
	"github.com/gin-gonic/gin/binding"
)

func Main(config *config.Config) {
	binding.Validator = nil

	httpServer := httpserver.New(httpserver.WithAddress(config.Server.Address))
	serverErr := make(chan error, 1)

	go func() {
		serverErr <- httpServer.Start()
	}()

	select {
	case err := <-serverErr:
		fmt.Errorf("Ошибка запуска сервера: %v", err)
	}
}
