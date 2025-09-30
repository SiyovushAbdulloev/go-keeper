package sync

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	"net/http"
	"time"

	syncuc "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/sync"
	"github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/userIdFromCtx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	uc *syncuc.UseCase
}

func New(uc *syncuc.UseCase) *Handler {
	return &Handler{uc: uc}
}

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
