package repository

import "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"

type AuthRepository interface {
	Register(*user.User) (*user.User, error)
	GetUserByUsername(string) (*user.User, error)
	GetUserByID(id int) (*user.User, error)
}
