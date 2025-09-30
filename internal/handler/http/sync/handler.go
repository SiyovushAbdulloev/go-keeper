// Package sync содержит HTTP-хендлеры для операций синхронизации данных
// между клиентом и сервером: получение дельты изменений (pull) и применение
// клиентских операций (push).
package sync

import (
	"net/http"
	"time"

	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	syncuc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/sync"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/userIdFromCtx"
	"github.com/gin-gonic/gin"
)

// Handler предоставляет HTTP-эндпоинты синхронизации.
// Ожидается, что доступ к методам защищён middleware аутентификации.
type Handler struct {
	uc *syncuc.UseCase
}

// New создаёт новый HTTP-хендлер синхронизации.
func New(uc *syncuc.UseCase) *Handler {
	return &Handler{uc: uc}
}

// Pull обрабатывает GET /api/sync/pull.
// Принимает параметр query `since` в формате RFC3339 (UTC) и возвращает
// структуру с серверной меткой времени и списком изменений пользователя
// (включая удалённые элементы через deleted_at).
// Если параметр не передан — используется «начало времён» (Unix epoch).
func (h *Handler) Pull(c *gin.Context) {
	uid, ok := userIdFromCtx.UserIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	sinceStr := c.Query("since")
	var since time.Time
	if sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "bad since"})
			return
		}
		since = t
	} else {
		since = time.Unix(0, 0).UTC()
	}
	out, err := h.uc.Pull(uid, since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

// Push обрабатывает POST /api/sync/push.
// Принимает JSON с массивом операций (create/update/delete) и применяет их
// к данным пользователя с оптимистичной блокировкой по updated_at.
// В ответе возвращает массив результатов (created/ok/conflict/not_found).
func (h *Handler) Push(c *gin.Context) {
	uid, ok := userIdFromCtx.UserIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	var in PushRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	ops := make([]syncuc.PushInput, 0, len(in.Ops))
	for _, o := range in.Ops {
		ops = append(ops, syncuc.PushInput{
			ID: o.ID, Type: item.ItemType(o.Type), Title: o.Title,
			Meta: o.Meta, Data: o.Data, FileID: o.FileID,
			Deleted: o.Deleted, ClientUpdatedAt: o.ClientUpdatedAt,
		})
	}
	res, err := h.uc.Push(uid, ops)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": res})
}
