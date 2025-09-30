// Package httpserver содержит функциональные опции для настройки HTTP-сервера.
package httpserver

// Option — функция-конфигуратор для Server.
// Используется паттерн функциональных опций: New(opts ...Option).
type Option func(*Server)

// WithAddress задаёт адрес (host:port), на котором будет запущен сервер.
func WithAddress(address string) Option {
	return func(s *Server) {
		s.Address = address
	}
}
