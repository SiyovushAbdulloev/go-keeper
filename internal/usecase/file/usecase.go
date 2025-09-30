// Package file содержит бизнес-логику загрузки/получения/удаления файлов.
package file

import (
	"crypto/sha256"
	"errors"

	fentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/file"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
)

// UseCase инкапсулирует операции с файлами и ограничения (например, maxSize).
type UseCase struct {
	repo    repository.FilesRepository
	maxSize int64
}

// New создаёт UseCase для файлов. Если maxSize <= 0, используется значение по умолчанию 10 МБ.
func New(repo repository.FilesRepository, maxSize int64) *UseCase {
	if maxSize <= 0 {
		maxSize = 10 << 20
	}
	return &UseCase{repo: repo, maxSize: maxSize}
}

// CreateOutput — ответ при успешной загрузке файла.
type CreateOutput struct {
	ID     int64  `json:"file_id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 []byte `json:"sha256"`
}

// Create валидирует вход, считает SHA-256 и сохраняет файл.
func (uc *UseCase) Create(userID int64, name string, content []byte) (CreateOutput, error) {
	if userID <= 0 || name == "" || len(content) == 0 {
		return CreateOutput{}, customError.ErrInvalidValue
	}
	if int64(len(content)) > uc.maxSize {
		return CreateOutput{}, errors.New("file too large")
	}
	sum := sha256.Sum256(content)

	id, err := uc.repo.Create(&fentity.File{
		UserID:  userID,
		Name:    name,
		Size:    int64(len(content)),
		SHA256:  sum[:],
		Content: content,
	})
	if err != nil {
		return CreateOutput{}, err
	}
	return CreateOutput{ID: id, Name: name, Size: int64(len(content)), SHA256: sum[:]}, nil
}

// Get возвращает файл пользователя по ID.
func (uc *UseCase) Get(userID, id int64) (*fentity.File, error) {
	return uc.repo.Get(userID, id)
}

// Delete удаляет файл пользователя по ID.
func (uc *UseCase) Delete(userID, id int64) error {
	return uc.repo.Delete(userID, id)
}
