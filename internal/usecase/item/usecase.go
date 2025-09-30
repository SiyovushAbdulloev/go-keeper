// Package item реализует бизнес-логику работы с элементами хранилища.
package item

import (
	"time"

	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
)

// UseCase инкапсулирует сценарии создания, чтения, обновления и удаления элементов.
type UseCase struct {
	repo repository.ItemsRepository
}

// New создаёт UseCase для items.
func New(repo repository.ItemsRepository) *UseCase {
	return &UseCase{repo: repo}
}

// CreateInput — данные для создания элемента.
type CreateInput struct {
	Type   it.ItemType            `json:"type"`
	Title  string                 `json:"title"`
	Meta   map[string]interface{} `json:"meta"`
	Data   map[string]interface{} `json:"data,omitempty"`
	FileID *int64                 `json:"file_id,omitempty"`
}

// UpdateInput — данные для обновления элемента (без смены типа).
type UpdateInput struct {
	Title  string                 `json:"title"`
	Meta   map[string]interface{} `json:"meta"`
	Data   map[string]interface{} `json:"data,omitempty"`
	FileID *int64                 `json:"file_id,omitempty"`
}

// Create валидирует вход и создаёт элемент пользователя.
func (uc *UseCase) Create(userID int64, in CreateInput) (int64, error) {
	if err := validateCreate(in); err != nil {
		return 0, err
	}
	itm := &it.Item{
		UserID:   userID,
		Type:     in.Type,
		Title:    in.Title,
		Meta:     in.Meta,
		Data:     in.Data,
		FileID:   in.FileID,
		Revision: 1,
	}
	return uc.repo.Create(itm)
}

// GetByID возвращает элемент по ID.
func (uc *UseCase) GetByID(userID, id int64) (*it.Item, error) {
	return uc.repo.GetByID(userID, id)
}

// List возвращает постраничный список элементов с фильтрами.
func (uc *UseCase) List(userID int64, ty *it.ItemType, q string, page, limit int) ([]it.Item, error) {
	return uc.repo.List(userID, ty, q, page, limit)
}

// Update валидирует вход и обновляет элемент.
func (uc *UseCase) Update(userID, id int64, in UpdateInput) error {
	if err := validateUpdate(in); err != nil {
		return err
	}
	return uc.repo.Update(userID, id, &it.Item{
		Title:  in.Title,
		Meta:   in.Meta,
		Data:   in.Data,
		FileID: in.FileID,
	})
}

// Delete выполняет мягкое удаление элемента.
func (uc *UseCase) Delete(userID, id int64) error {
	return uc.repo.SoftDelete(userID, id)
}

func validateCreate(in CreateInput) error {
	if in.Title == "" || len(in.Title) > 200 {
		return customError.ErrInvalidValue
	}
	switch in.Type {
	case it.ItemLogin:
		if in.Data == nil || strEmpty(in.Data["login"]) || strEmpty(in.Data["password"]) {
			return customError.ErrInvalidValue
		}
	case it.ItemText:
	case it.ItemCard:
		num, _ := in.Data["number"].(string)
		if num == "" || !luhn(num) {
			return customError.ErrInvalidValue
		}
		if m, ok := asInt(in.Data["exp_month"]); !ok || m < 1 || m > 12 {
			return customError.ErrInvalidValue
		}
		if y, ok := asInt(in.Data["exp_year"]); !ok || y < time.Now().Year() {
			// допустимо ослабить правило при необходимости
			return customError.ErrInvalidValue
		}
	case it.ItemBinary:
		if in.FileID == nil {
			return customError.ErrInvalidValue
		}
	default:
		return customError.ErrInvalidValue
	}
	return nil
}

func validateUpdate(in UpdateInput) error {
	if in.Title == "" || len(in.Title) > 200 {
		return customError.ErrInvalidValue
	}

	if in.Data != nil {
		if num, ok := in.Data["number"].(string); ok && num != "" && !luhn(num) {
			return customError.ErrInvalidValue
		}
		if m, ok := asInt(in.Data["exp_month"]); ok && (m < 1 || m > 12) {
			return customError.ErrInvalidValue
		}
		if y, ok := asInt(in.Data["exp_year"]); ok && y < time.Now().Year() {
			return customError.ErrInvalidValue
		}
	}
	return nil
}

func strEmpty(v any) bool { s, _ := v.(string); return s == "" }
func asInt(v any) (int, bool) {
	switch t := v.(type) {
	case float64:
		return int(t), true
	case int:
		return t, true
	default:
		return 0, false
	}
}
func luhn(num string) bool {
	sum := 0
	dbl := false
	for i := len(num) - 1; i >= 0; i-- {
		c := num[i]
		if c < '0' || c > '9' {
			return false
		}
		n := int(c - '0')
		if dbl {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		dbl = !dbl
	}
	return sum%10 == 0
}
