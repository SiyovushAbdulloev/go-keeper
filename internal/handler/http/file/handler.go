// Package file содержит HTTP-хендлеры загрузки, скачивания и удаления файлов.
package file

import (
	"bytes"
	"encoding/hex"
	"errors"
	httpError "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/error"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/parseIdParam"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/userIdFromCtx"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"path/filepath"
)

// Handler реализует эндпоинты /api/files.
type Handler struct {
	uc ucase.FilesUseCase
}

// New создаёт HTTP-хендлер файлов.
func New(uc ucase.FilesUseCase) *Handler { return &Handler{uc: uc} }

// Upload обрабатывает multipart-загрузку файла и возвращает file_id.
func (h *Handler) Upload(c *gin.Context) {
	userID, ok := userIdFromCtx.UserIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: "file is required"})
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: "cannot open file"})
		return
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: "cannot read file"})
		return
	}

	name := c.PostForm("name")
	if name == "" {
		name = filepath.Base(fh.Filename)
	}
	out, err := h.uc.Create(userID, name, content)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, customError.ErrInvalidValue) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"file_id": out.ID,
		"name":    out.Name,
		"size":    out.Size,
		"sha256":  hex.EncodeToString(out.SHA256),
	})
}

// Download отдаёт содержимое файла по ID с заголовком Content-Disposition.
func (h *Handler) Download(c *gin.Context) {
	userID, ok := userIdFromCtx.UserIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	id, err := parseIdParam.ParseIDParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	f, err := h.uc.Get(userID, id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, customError.ErrNotFoundEntity) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	reader := bytes.NewReader(f.Content)

	headers := map[string]string{
		"Content-Disposition": `attachment; filename="` + f.Name + `"`,
	}
	c.DataFromReader(http.StatusOK, f.Size, "application/octet-stream", reader, headers)
}

// Delete удаляет файл по ID.
func (h *Handler) Delete(c *gin.Context) {
	userID, ok := userIdFromCtx.UserIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	id, err := parseIdParam.ParseIDParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	if err := h.uc.Delete(userID, id); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, customError.ErrNotFoundEntity) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

type bytesReader struct{ b []byte }

func (r bytesReader) Read(p []byte) (int, error) {
	n := copy(p, r.b)
	r.b = r.b[n:]
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}
func (r bytesReader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case 0:
		if offset < 0 || offset > int64(len(r.b)) {
			return 0, io.EOF
		}
		r.b = r.b[offset:]
		return offset, nil
	default:
		return 0, io.EOF
	}
}
