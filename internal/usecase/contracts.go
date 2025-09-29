package usecase

import (
	it "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	items "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/item"
)

type AuthUseCase interface {
	Register(*user.User) (string, error)
	GetUserByUsername(string) (*user.User, error)
	Login(*user.User) (string, error)
}

type ItemsUseCase interface {
	Create(userID int64, in items.CreateInput) (int64, error)
	GetByID(userID, id int64) (*it.Item, error)
	List(userID int64, ty *it.ItemType, q string, page, limit int) ([]it.Item, error)
	Update(userID, id int64, in items.UpdateInput) error
	Delete(userID, id int64) error
}
