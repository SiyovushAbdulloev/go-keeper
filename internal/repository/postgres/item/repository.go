// Package item реализует доступ к таблице items: CRUD, мягкое удаление,
// а также вспомогательные методы для синхронизации (дельта-выборка и
// оптимистичная блокировка по updated_at).
package item

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/postgres"
	"github.com/jackc/pgx/v5"
)

// Repository инкапсулирует операции с таблицей items.
type Repository struct {
	DB *postgres.Postgres
}

// New создаёт репозиторий для items.
func New(db *postgres.Postgres) *Repository {
	return &Repository{DB: db}
}

// Create добавляет новый item и возвращает его ID.
func (r *Repository) Create(in *it.Item) (int64, error) {
	ctx := context.Background()
	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	metaJSON, _ := json.Marshal(in.Meta)
	var dataJSON []byte
	if in.Data != nil {
		dataJSON, _ = json.Marshal(in.Data)
	}

	q := r.DB.Builder.
		Insert("items").
		Columns("user_id", "type", "title", "meta", "data", "file_id", "revision", "created_at", "updated_at").
		Values(in.UserID, in.Type, in.Title, metaJSON, dataJSON, in.FileID, 1, time.Now(), time.Now()).
		Suffix("RETURNING id")

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var id int64
	if err = tx.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// GetByID возвращает item пользователя по ID.
// Возвращает customError.ErrNotFoundEntity, если запись не найдена или удалена.
func (r *Repository) GetByID(userID, id int64) (*it.Item, error) {
	ctx := context.Background()

	q := r.DB.Builder.
		Select("id", "user_id", "type", "title", "meta", "data", "file_id", "revision", "created_at", "updated_at", "deleted_at").
		From("items").
		Where(squirrel.Eq{"id": id, "user_id": userID}).
		Where("deleted_at IS NULL").
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var (
		metaB, dataB []byte
		out          it.Item
	)
	err = r.DB.Pool.QueryRow(ctx, sql, args...).Scan(
		&out.ID, &out.UserID, &out.Type, &out.Title, &metaB, &dataB, &out.FileID, &out.Revision, &out.CreatedAt, &out.UpdatedAt, &out.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, customError.ErrNotFoundEntity
		}
		return nil, err
	}

	_ = json.Unmarshal(metaB, &out.Meta)
	if len(dataB) > 0 {
		_ = json.Unmarshal(dataB, &out.Data)
	}
	return &out, nil
}

// List возвращает список item'ов пользователя с пагинацией и фильтрами.
func (r *Repository) List(userID int64, ty *it.ItemType, qStr string, page, limit int) ([]it.Item, error) {
	ctx := context.Background()

	if page < 1 {
		page = 1
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	offset := (page - 1) * limit

	sb := r.DB.Builder.
		Select("id", "user_id", "type", "title", "meta", "data", "file_id", "revision", "created_at", "updated_at", "deleted_at").
		From("items").
		Where(squirrel.Eq{"user_id": userID}).
		Where("deleted_at IS NULL").
		OrderBy("updated_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit))

	if ty != nil && *ty != "" {
		sb = sb.Where(squirrel.Eq{"type": *ty})
	}
	if qStr != "" {
		sb = sb.Where("title ILIKE ?", "%"+qStr+"%")
	}

	sql, args, err := sb.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []it.Item
	for rows.Next() {
		var (
			metaB, dataB []byte
			itm          it.Item
		)
		if err := rows.Scan(
			&itm.ID, &itm.UserID, &itm.Type, &itm.Title, &metaB, &dataB, &itm.FileID, &itm.Revision, &itm.CreatedAt, &itm.UpdatedAt, &itm.DeletedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaB, &itm.Meta)
		if len(dataB) > 0 {
			_ = json.Unmarshal(dataB, &itm.Data)
		}
		res = append(res, itm)
	}
	return res, rows.Err()
}

// Update обновляет поля item и увеличивает revision.
// Если запись не найдена — возвращает customError.ErrNotFoundEntity.
func (r *Repository) Update(userID, id int64, upd *it.Item) error {
	ctx := context.Background()
	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	metaJSON, _ := json.Marshal(upd.Meta)
	var dataJSON []byte
	if upd.Data != nil {
		dataJSON, _ = json.Marshal(upd.Data)
	}

	ub := r.DB.Builder.
		Update("items").
		Set("title", upd.Title).
		Set("meta", metaJSON).
		Set("data", dataJSON).
		Set("file_id", upd.FileID).
		Set("updated_at", time.Now()).
		Set("revision", squirrel.Expr("revision + 1")).
		Where(squirrel.Eq{"id": id, "user_id": userID}).
		Where("deleted_at IS NULL")

	sql, args, err := ub.ToSql()
	if err != nil {
		return err
	}

	ct, err := tx.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return customError.ErrNotFoundEntity
	}

	return tx.Commit(ctx)
}

// SoftDelete помечает item удалённым (deleted_at=now(), revision+1).
func (r *Repository) SoftDelete(userID, id int64) error {
	ctx := context.Background()
	cmd, err := r.DB.Pool.Exec(ctx,
		`UPDATE items SET deleted_at=now(), revision=revision+1 WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL`,
		id, userID,
	)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return customError.ErrNotFoundEntity
	}
	return nil
}

// ListSince возвращает «дельту» изменений пользователя, произошедших после момента since.
// В выборку попадают:
//   - все записи с updated_at > since;
//   - все записи, помеченные удалёнными, у которых deleted_at > since.
//
// Сортировка — по GREATEST(updated_at, COALESCE(deleted_at, 'epoch')) ASC, чтобы
// применялась в хронологическом порядке.
func (r *Repository) ListSince(userID int64, since time.Time) ([]it.Item, error) {
	ctx := context.Background()
	sb := r.DB.Builder.
		Select("id", "user_id", "type", "title", "meta", "data", "file_id", "revision", "created_at", "updated_at", "deleted_at").
		From("items").
		Where(squirrel.Eq{"user_id": userID}).
		Where("(updated_at > ? OR (deleted_at IS NOT NULL AND deleted_at > ?))", since, since).
		OrderBy("GREATEST(updated_at, COALESCE(deleted_at,'epoch')) ASC")

	sql, args, err := sb.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []it.Item
	for rows.Next() {
		var metaB, dataB []byte
		var x it.Item
		if err := rows.Scan(&x.ID, &x.UserID, &x.Type, &x.Title, &metaB, &dataB, &x.FileID, &x.Revision, &x.CreatedAt, &x.UpdatedAt, &x.DeletedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaB, &x.Meta)
		if len(dataB) > 0 {
			_ = json.Unmarshal(dataB, &x.Data)
		}
		res = append(res, x)
	}
	return res, rows.Err()
}

// UpdateIfFresh выполняет обновление записи при условии, что версия на сервере
// совпадает с версией клиента (оптимистичная блокировка).
//
// Сравнение идёт по точному равенству updated_at = clientUpdatedAt (серверные метки).
// При успехе увеличивается revision, выставляется новый updated_at (now) и
// возвращается (now, true, nil). Если RowsAffected=0 — элемент не найден или
// возник конфликт версий: возвращается (time.Time{}, false, nil).
func (r *Repository) UpdateIfFresh(userID, id int64, upd *it.Item, clientUpdatedAt time.Time) (time.Time, bool, error) {
	ctx := context.Background()
	tx, err := r.DB.Pool.Begin(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	defer tx.Rollback(ctx)

	metaJSON, _ := json.Marshal(upd.Meta)
	var dataJSON []byte
	if upd.Data != nil {
		dataJSON, _ = json.Marshal(upd.Data)
	}

	now := time.Now()
	cmd, err := tx.Exec(ctx, `
        UPDATE items
           SET title=$1, meta=$2, data=$3, file_id=$4,
               revision=revision+1, updated_at=$5
         WHERE id=$6 AND user_id=$7
           AND deleted_at IS NULL
           AND updated_at = $8
    `, upd.Title, metaJSON, dataJSON, upd.FileID, now, id, userID, clientUpdatedAt)
	if err != nil {
		return time.Time{}, false, err
	}
	if cmd.RowsAffected() == 0 {
		// либо не найдено, либо конфликт версии
		return time.Time{}, false, nil
	}
	if err := tx.Commit(ctx); err != nil {
		return time.Time{}, false, err
	}
	return now, true, nil
}

// SoftDeleteIfFresh помечает запись удалённой при совпадении версии (updated_at)
// с клиентской меткой clientUpdatedAt. При успехе увеличивает revision,
// выставляет deleted_at=now() и возвращает (true, nil).
// Если RowsAffected=0 — элемент не найден или версия устарела: (false, nil).
func (r *Repository) SoftDeleteIfFresh(userID, id int64, clientUpdatedAt time.Time) (bool, error) {
	ctx := context.Background()
	cmd, err := r.DB.Pool.Exec(ctx, `
        UPDATE items
           SET deleted_at=now(), revision=revision+1
         WHERE id=$1 AND user_id=$2
           AND deleted_at IS NULL
           AND updated_at = $3
    `, id, userID, clientUpdatedAt)
	if err != nil {
		return false, err
	}
	if cmd.RowsAffected() == 0 {
		return false, nil
	}
	return true, nil
}
