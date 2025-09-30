// Package auth содержит бизнес-логику аутентификации: регистрация, вход, выпуск JWT.
package auth

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/hash"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/jwt"
	"time"
)

// UseCase реализует сценарии регистрации и входа пользователя.
type UseCase struct {
	repo      repository.AuthRepository
	jwtSecret string
	jwtExpire time.Duration
}

// New создаёт UseCase аутентификации.
func New(repo repository.AuthRepository, jwtSecret string, jwtExpire time.Duration) *UseCase {
	return &UseCase{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

// Register создаёт пользователя и возвращает JWT для последующей авторизации.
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

// GetUserByUsername возвращает пользователя по логину.
func (uc *UseCase) GetUserByUsername(username string) (*user.User, error) {
	return uc.repo.GetUserByUsername(username)
}

// Login проверяет пароль и возвращает новый JWT при успехе.
func (uc *UseCase) Login(u *user.User) (string, error) {
	oldPassword := u.Password
	u, err := uc.repo.GetUserByUsername(u.Username)
	if err != nil {
		return "", customError.ErrNotFoundEntity
	}

	if !hash.CheckPassword(oldPassword, u.Password) {
		return "", customError.ErrPasswordNotMatchEntity
	}

	token, err := jwt.JWTString(u.ID, uc.jwtSecret, uc.jwtExpire)
	if err != nil {
		return "", err
	}

	return token, nil
}
