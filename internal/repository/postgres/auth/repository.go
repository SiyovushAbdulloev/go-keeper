package auth

import (
	"context"
	"errors"
	"github.com/Masterminds/squirrel"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/hash"
	"github.com/jackc/pgx/v5"
	"time"
)

type Repository struct {
	DB *postgres.Postgres
}

func New(db *postgres.Postgres) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) Register(u *user.User) (*user.User, error) {
	hashPassword, err := hash.HashPassword(u.Password)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	now := time.Now()
	query := r.DB.Builder.Insert("users").
		Columns("username", "password", "created_at", "updated_at").
		Values(u.Username, hashPassword, now, now).
		Suffix("RETURNING id")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, sql, args...).Scan(&u.ID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return u, nil
}

func (r *Repository) GetUserByUsername(username string) (*user.User, error) {
	ctx := context.Background()
	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := r.DB.Builder.
		Select("id, username, password").
		From("users").
		Where(squirrel.Eq{"username": username})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var u user.User

	err = tx.QueryRow(ctx, sql, args...).Scan(&u.ID, &u.Username, &u.Password)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	return &u, nil
}

func (r *Repository) GetUserByID(id int) (*user.User, error) {
	ctx := context.Background()

	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := r.DB.Builder.
		Select("id, username, password").
		From("users").
		Where(squirrel.Eq{"id": id})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	var u user.User
	err = tx.QueryRow(ctx, sql, args...).Scan(&u.ID, &u.Username, &u.Password)
	if err != nil {
		return nil, err
	}

	return &u, nil
}
