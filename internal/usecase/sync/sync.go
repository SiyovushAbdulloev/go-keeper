package sync

import (
	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	"time"
)

type UseCase struct {
	repo repository.ItemsRepository
}

func New(repo repository.ItemsRepository) *UseCase {
	return &UseCase{repo: repo}
}

type PullResp struct {
	ServerTime time.Time `json:"server_time"`
	Items      []it.Item `json:"items"`
}

func (uc *UseCase) Pull(userID int64, since time.Time) (PullResp, error) {
	items, err := uc.repo.ListSince(userID, since)
	if err != nil {
		return PullResp{}, err
	}
	return PullResp{ServerTime: time.Now(), Items: items}, nil
}

type PullOutput struct {
	ServerTime time.Time `json:"server_time"`
	Items      []it.Item `json:"items"`
}

// PushInput — одна операция для push.
type PushInput struct {
	ID              *int64         `json:"id,omitempty"`   // nil/0 => create
	Type            it.ItemType    `json:"type,omitempty"` // обязателен для create
	Title           string         `json:"title,omitempty"`
	Meta            map[string]any `json:"meta,omitempty"`
	Data            map[string]any `json:"data,omitempty"`
	FileID          *int64         `json:"file_id,omitempty"`
	Deleted         bool           `json:"deleted,omitempty"`
	ClientUpdatedAt *time.Time     `json:"client_updated_at,omitempty"` // обязателен для update/delete
}

// PushResult — результат обработки одной операции.
type PushResult struct {
	Index     int        `json:"index"`
	Status    string     `json:"status"`               // "created" | "ok" | "conflict" | "not_found" | "error"
	ID        *int64     `json:"id,omitempty"`         // для created
	Item      *it.Item   `json:"item,omitempty"`       // серверная версия при конфликте
	UpdatedAt *time.Time `json:"updated_at,omitempty"` // новый updated_at при ok
}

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
		case op.Deleted:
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
				// попробуем понять — существует ли элемент?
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
				// вернём текущую серверную версию для удобства клиента
				cur, _ := uc.repo.GetByID(userID, *op.ID)
				res = append(res, PushResult{Index: i, Status: "conflict", Item: cur})
			} else {
				res = append(res, PushResult{Index: i, Status: "ok", UpdatedAt: &newAt})
			}
		}
	}
	return res, nil
}
