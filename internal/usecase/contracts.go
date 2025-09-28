package usecase

import "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"

type AuthUseCase interface {
	Register(*user.User) (string, error)
	GetUserByUsername(string) (*user.User, error)
	Login(*user.User) (string, error)
}
