package repository

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"time"
)

type AuthRepository interface {
	Register(*user.User) (*user.User, error)
	GetUserByUsername(string) (*user.User, error)
	GetUserByID(id int) (*user.User, error)
}

type ItemsRepository interface {
	Create(it *item.Item) (int64, error)
	GetByID(userID, id int64) (*item.Item, error)
	List(userID int64, ty *item.ItemType, q string, page, limit int) ([]item.Item, error)
	Update(userID, id int64, upd *item.Item) error
	SoftDelete(userID, id int64) error

	ListSince(userID int64, since time.Time) ([]item.Item, error)
	UpdateIfFresh(userID, id int64, upd *item.Item, clientUpdatedAt time.Time) (serverUpdatedAt time.Time, ok bool, err error)
	SoftDeleteIfFresh(userID, id int64, clientUpdatedAt time.Time) (ok bool, err error)
}

type FilesRepository interface {
	Create(f *file.File) (int64, error)
	Get(userID, id int64) (*file.File, error)
	Delete(userID, id int64) error
}
