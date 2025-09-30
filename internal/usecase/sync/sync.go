// Package sync содержит бизнес-логику синхронизации данных между клиентом и сервером:
// выдача дельты изменений (Pull) и применение клиентских операций (Push) с
// оптимистичной блокировкой по полю updated_at.
package sync

import (
	"time"

	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
)

// UseCase инкапсулирует сценарии синхронизации для сущности items.
type UseCase struct {
	repo repository.ItemsRepository
}

// New создаёт UseCase синхронизации.
func New(repo repository.ItemsRepository) *UseCase {
	return &UseCase{repo: repo}
}

// PullResp — ответ метода Pull: серверная метка времени и список изменений.
// ServerTime — текущие серверные дата/время (рекомендуется UTC).
// Items — элементы, изменённые/удалённые после указанного момента.
type PullResp struct {
	ServerTime time.Time `json:"server_time"`
	Items      []it.Item `json:"items"`
}

// Pull возвращает дельту изменений пользователя userID,
// произошедших после момента since. В ответе также возвращает текущую
// серверную метку времени (её имеет смысл сохранить как last_sync).
func (uc *UseCase) Pull(userID int64, since time.Time) (PullResp, error) {
	items, err := uc.repo.ListSince(userID, since)
	if err != nil {
		return PullResp{}, err
	}
	return PullResp{ServerTime: time.Now(), Items: items}, nil
}

// PullOutput — совместимая с PullResp форма ответа.
// Оставлена для удобства, если требуется альтернативное именование типа.
type PullOutput struct {
	ServerTime time.Time `json:"server_time"`
	Items      []it.Item `json:"items"`
}

// PushInput — одна клиентская операция для Push.
// Если ID отсутствует или равен 0 — операция трактуется как создание.
// Для update/delete необходимо передавать ClientUpdatedAt (сервер сравнивает
// её с текущим updated_at записи).
type PushInput struct {
	ID              *int64         `json:"id,omitempty"`                // nil/0 => create
	Type            it.ItemType    `json:"type,omitempty"`              // обязателен для create
	Title           string         `json:"title,omitempty"`             // заголовок (create/update)
	Meta            map[string]any `json:"meta,omitempty"`              // метаданные (create/update)
	Data            map[string]any `json:"data,omitempty"`              // содержимое (create/update)
	FileID          *int64         `json:"file_id,omitempty"`           // для binary (create/update)
	Deleted         bool           `json:"deleted,omitempty"`           // true => delete
	ClientUpdatedAt *time.Time     `json:"client_updated_at,omitempty"` // обязателен для update/delete
}

// PushResult — результат обработки одной операции Push.
// Status принимает значения: "created" | "ok" | "conflict" | "not_found" | "error".
// При "created" заполняется ID; при "ok" — UpdatedAt; при "conflict" — Item.
type PushResult struct {
	Index     int        `json:"index"`                // порядковый номер операции из входного массива
	Status    string     `json:"status"`               // created | ok | conflict | not_found | error
	ID        *int64     `json:"id,omitempty"`         // идентификатор созданного элемента
	Item      *it.Item   `json:"item,omitempty"`       // актуальная серверная версия при конфликте
	UpdatedAt *time.Time `json:"updated_at,omitempty"` // новый updated_at при успешном обновлении
}

// Push применяет набор клиентских операций для пользователя userID.
// Для create создаёт запись; для update/delete использует оптимистичную
// блокировку (updated_at == ClientUpdatedAt). Возвращает массив результатов
// с пометками created/ok/conflict/not_found/error.
func (uc *UseCase) Push(userID int64, ops []PushInput) ([]PushResult, error) {
	res := make([]PushResult, 0, len(ops))
	for i, op := range ops {
		switch {
		case op.ID == nil || *op.ID == 0: // CREATE
			itm := &it.Item{
				UserID: userID, Type: op.Type, Title: op.Title,
				Meta: op.Meta, Data: op.Data, FileID: op.FileID, Revision: 1,
			}
			id, err := uc.repo.Create(itm)
			if err != nil {
				res = append(res, PushResult{Index: i, Status: "error"})
				continue
			}
			res = append(res, PushResult{Index: i, Status: "created", ID: &id})

		case op.Deleted: // DELETE (soft)
			if op.ClientUpdatedAt == nil {
				res = append(res, PushResult{Index: i, Status: "conflict"})
				continue
			}
			ok, err := uc.repo.SoftDeleteIfFresh(userID, *op.ID, *op.ClientUpdatedAt)
			if err != nil {
				res = append(res, PushResult{Index: i, Status: "error"})
				continue
			}
			if !ok {
				// Понять причину: не найдено или конфликт
				if _, err := uc.repo.GetByID(userID, *op.ID); err != nil {
					res = append(res, PushResult{Index: i, Status: "not_found"})
				} else {
					res = append(res, PushResult{Index: i, Status: "conflict"})
				}
			} else {
				res = append(res, PushResult{Index: i, Status: "ok"})
			}

		default: // UPDATE
			if op.ClientUpdatedAt == nil {
				res = append(res, PushResult{Index: i, Status: "conflict"})
				continue
			}
			upd := &it.Item{Title: op.Title, Meta: op.Meta, Data: op.Data, FileID: op.FileID}
			newAt, ok, err := uc.repo.UpdateIfFresh(userID, *op.ID, upd, *op.ClientUpdatedAt)
			if err != nil {
				res = append(res, PushResult{Index: i, Status: "error"})
				continue
			}
			if !ok {
				// Вернуть серверную версию для разрешения конфликта на клиенте.
				cur, _ := uc.repo.GetByID(userID, *op.ID)
				res = append(res, PushResult{Index: i, Status: "conflict", Item: cur})
			} else {
				res = append(res, PushResult{Index: i, Status: "ok", UpdatedAt: &newAt})
			}
		}
	}
	return res, nil
}
