// Package postgres предоставляет обёртку над pgxpool.Pool и заранее
// сконфигурированный SQL-билдер (Masterminds/squirrel) для удобной работы
// с PostgreSQL в проекте GophKeeper.
package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// _defaultMaxPoolSize — дефолтный размер пула подключений.
	_defaultMaxPoolSize = 1
	// _defaultConnAttempts — дефоличное число попыток установить соединение.
	_defaultConnAttempts = 3
)

// Postgres инкапсулирует пул подключений к PostgreSQL (pgxpool.Pool)
// и SQL-билдер Squirrel (с плейсхолдерами вида $1, $2, ...).
type Postgres struct {
	maxPoolSize  int
	connAttempts int

	// Builder — преднастроенный StatementBuilder с Dollar-плейсхолдерами.
	Builder squirrel.StatementBuilderType
	// Pool — пул соединений pgx.
	Pool *pgxpool.Pool
}

// New создаёт новый экземпляр Postgres, устанавливает соединение с БД
// через pgxpool и инициализирует SQL-билдер Squirrel.
//
// Поддерживаются функциональные опции (см. пакет options), позволяющие
// переопределять поведение (например, размер пула или число попыток).
// Функция предпринимает несколько попыток подключения (connAttempts) с
// экспоненциальной задержкой между ними. При неуспехе возвращает ошибку.
func New(url string, opts ...Option) (*Postgres, error) {
	pg := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
	}

	for _, opt := range opts {
		opt(pg)
	}

	pg.Builder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	var err error
	for i := 0; i < pg.connAttempts; i++ {
		pg.Pool, err = pgxpool.New(context.Background(), url)
		if err == nil {
			break
		}

		log.Printf("Postgres is trying to connect, attempts left: %d", pg.connAttempts)
		pg.connAttempts--

		time.Sleep(time.Second * time.Duration(i*2+1))
	}

	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - connAttempts == 0: %w", err)
	}

	return pg, nil
}

// Close корректно закрывает пул соединений с БД.
func (pg *Postgres) Close() {
	if pg.Pool != nil {
		pg.Pool.Close()
	}
}
