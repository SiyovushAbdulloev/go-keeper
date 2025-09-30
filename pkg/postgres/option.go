// Package postgres содержит функциональные опции для настройки клиента Postgres.
package postgres

// Option — функция-конфигуратор для *Postgres.
// Используется паттерн функциональных опций: New(dsn, opts...).
type Option func(*Postgres)

// MaxPoolSize задаёт максимальный размер пула соединений.
func MaxPoolSize(size int) Option {
	return func(c *Postgres) {
		c.maxPoolSize = size
	}
}

// ConnAttempts задаёт количество попыток подключения к БД при инициализации.
func ConnAttempts(attempts int) Option {
	return func(c *Postgres) {
		c.connAttempts = attempts
	}
}
