// Package hash содержит утилиты для безопасного хеширования паролей.
package hash

import "golang.org/x/crypto/bcrypt"

// HashPassword возвращает bcrypt-хеш для переданного пароля.
// Используется стандартная стоимость bcrypt.DefaultCost.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// HashPassword возвращает bcrypt-хеш для переданного пароля.
// Используется стандартная стоимость bcrypt.DefaultCost.
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
