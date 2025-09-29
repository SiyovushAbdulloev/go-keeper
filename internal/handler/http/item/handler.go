package item

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	ientity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	httpError "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/error"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/gin-gonic/gin"
	"github.com/mailru/easyjson"
)

type Handler struct {
	uc ucase.ItemsUseCase
}

func New(uc ucase.ItemsUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Create(c *gin.Context) {
	userID, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	var req CreateItemRequest
	body, err := io.ReadAll(c.Request.Body)
	if err != nil || len(body) == 0 {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}

	if err := easyjson.Unmarshal(body, &req); err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}

	id, err := h.uc.Create(userID, req.ToInput())
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, customError.ErrInvalidValue) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *Handler) Get(c *gin.Context) {
	userID, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	id, err := parseIDParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	it, err := h.uc.GetByID(userID, id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, customError.ErrNotFoundEntity) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, it)
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	var (
		q     = strings.TrimSpace(c.Query("q"))
		page  = parseIntDefault(c.Query("page"), 1)
		limit = parseIntDefault(c.Query("limit"), 50)
	)
	var ty *ientity.ItemType
	if t := c.Query("type"); t != "" {
		tmp := ientity.ItemType(t)
		ty = &tmp
	}
	items, err := h.uc.List(userID, ty, q, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) Update(c *gin.Context) {
	userID, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	id, err := parseIDParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	var req UpdateItemRequest
	body, err := io.ReadAll(c.Request.Body)
	if err != nil || len(body) == 0 {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	if err := easyjson.Unmarshal(body, &req); err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	if err := h.uc.Update(userID, id, req.ToInput()); err != nil {
		status := http.StatusInternalServerError
		switch err {
		case customError.ErrInvalidValue:
			status = http.StatusBadRequest
		case customError.ErrNotFoundEntity:
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Delete(c *gin.Context) {
	userID, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}
	id, err := parseIDParam(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, httpError.ErrorResponse{Message: customError.ErrInvalidValue.Error()})
		return
	}
	if err := h.uc.Delete(userID, id); err != nil {
		status := http.StatusInternalServerError
		if err == customError.ErrNotFoundEntity {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func userIDFromCtx(c *gin.Context) (int64, bool) {
	if v, ok := c.Get("user"); ok && v != nil {
		if u, ok := v.(*uentity.User); ok {
			return int64(u.ID), true
		}
	}
	return 0, false
}

func parseIDParam(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil && v > 0 {
		return v
	}
	return def
}
