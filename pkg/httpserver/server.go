// Package httpserver предоставляет тонкую обёртку над gin.Engine
// для запуска HTTP-сервера с параметром адреса и опциями конфигурации.
package httpserver

import (
	"github.com/gin-gonic/gin"
)

// Server инкапсулирует экземпляр gin.Engine и адрес,
// на котором будет запущен HTTP-сервер.
type Server struct {
	App     *gin.Engine // корневой роутер Gin
	Address string      // адрес и порт (например, "localhost:8080")
}

// New создаёт новый сервер с применением переданных опций.
// По умолчанию создаётся пустой gin.Engine (без стандартных middleware).
// Опции (например, WithAddress) могут быть использованы для настройки Address и т.п.
func New(opts ...Option) *Server {
	server := &Server{
		App:     nil,
		Address: "",
	}

	for _, opt := range opts {
		opt(server)
	}

	app := gin.New()
	server.App = app

	return server
}

// Start запускает HTTP-сервер на указанном адресе.
// Блокирует текущую горутину до остановки сервера.
func (s *Server) Start() error {
	return s.App.Run(s.Address)
}
