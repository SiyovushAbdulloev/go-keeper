package auth

import (
	"fmt"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/hash"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/jwt"
	"time"
)

type UseCase struct {
	repo      repository.AuthRepository
	jwtSecret string
	jwtExpire time.Duration
}

func New(repo repository.AuthRepository, jwtSecret string, jwtExpire time.Duration) *UseCase {
	return &UseCase{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

func (uc *UseCase) Register(u *user.User) (string, error) {
	u, err := uc.repo.Register(u)
	if err != nil {
		return "", err
	}

	token, err := jwt.JWTString(u.ID, uc.jwtSecret, uc.jwtExpire)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (uc *UseCase) GetUserByUsername(username string) (*user.User, error) {
	return uc.repo.GetUserByUsername(username)
}

func (uc *UseCase) Login(u *user.User) (string, error) {
	oldPassword := u.Password
	u, err := uc.repo.GetUserByUsername(u.Username)
	if err != nil {
		return "", customError.ErrNotFoundEntity
	}
	fmt.Println(u)
	if !hash.CheckPassword(oldPassword, u.Password) {
		return "", customError.ErrPasswordNotMatchEntity
	}

	token, err := jwt.JWTString(u.ID, uc.jwtSecret, uc.jwtExpire)
	if err != nil {
		return "", err
	}

	return token, nil
}
