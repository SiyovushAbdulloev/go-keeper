// Package filerepo реализует хранение бинарных файлов в таблице files.
package file

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	fentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/jackc/pgx/v5"
)

// Repository предоставляет операции CRUD для файлов.
type Repository struct{ DB *postgres.Postgres }

// New создаёт репозиторий файлов.
func New(db *postgres.Postgres) *Repository { return &Repository{DB: db} }

// Create сохраняет файл (имя, размер, sha256, содержимое) и возвращает ID.
func (r *Repository) Create(f *fentity.File) (int64, error) {
	ctx := context.Background()
	q := r.DB.Builder.
		Insert("files").
		Columns("user_id", "name", "size", "sha256", "content", "created_at").
		Values(f.UserID, f.Name, f.Size, f.SHA256, f.Content, time.Now()).
		Suffix("RETURNING id")
	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}
	var id int64
	if err := r.DB.Pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

// Get возвращает файл пользователя по ID.
// При отсутствии — customError.ErrNotFoundEntity.
func (r *Repository) Get(userID, id int64) (*fentity.File, error) {
	ctx := context.Background()
	q := r.DB.Builder.
		Select("id", "user_id", "name", "size", "sha256", "content", "created_at").
		From("files").
		Where(squirrel.Eq{"id": id, "user_id": userID}).
		Limit(1)
	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	var f fentity.File
	if err := r.DB.Pool.QueryRow(ctx, sql, args...).Scan(
		&f.ID, &f.UserID, &f.Name, &f.Size, &f.SHA256, &f.Content, &f.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, customError.ErrNotFoundEntity
		}
		return nil, err
	}
	return &f, nil
}

// Delete удаляет файл пользователя по ID.
func (r *Repository) Delete(userID, id int64) error {
	ctx := context.Background()
	cmd, err := r.DB.Pool.Exec(ctx, `DELETE FROM files WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return customError.ErrNotFoundEntity
	}
	return nil
}
