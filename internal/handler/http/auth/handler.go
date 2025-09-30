// Package auth содержит HTTP-хендлеры регистрации и входа.
package auth

import (
	u "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	httpError "github.com/SiyovushAbdulloev/gopher_keeper/internal/handler/http/error"
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase"
	customError "github.com/SiyovushAbdulloev/gopher_keeper/pkg/error"
	"github.com/gin-gonic/gin"
	"github.com/mailru/easyjson"
	"io"
	"net/http"
)

// Handler предоставляет эндпоинты /register и /login.
type Handler struct {
	uc usecase.AuthUseCase
}

// New создаёт HTTP-хендлер авторизации.
func New(uc usecase.AuthUseCase) *Handler {
	return &Handler{uc}
}

// Register регистрирует нового пользователя.
// При существующем пользователе — выполняет вход.
func (h *Handler) Register(ctx *gin.Context) {
	var user u.User

	body, err := io.ReadAll(ctx.Request.Body)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, httpError.ErrorResponse{
			Message: customError.ErrSomethingWentWrong.Error(),
		})
		return
	}

	err = easyjson.Unmarshal(body, &user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, httpError.ErrorResponse{
			Message: customError.ErrInvalidValue.Error(),
		})
		return
	}

	existedUser, _ := h.uc.GetUserByUsername(user.Username)
	if existedUser != nil {
		token, err := h.uc.Login(&user)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		ctx.SetCookie("Authorization", token, 3600, "/", "", false, true)
		ctx.JSON(http.StatusOK, gin.H{"token": token})
		return
	}

	token, err := h.uc.Register(&user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.SetCookie("Authorization", token, 3600, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

// Login выполняет вход по username/password и устанавливает cookie Authorization.
func (h *Handler) Login(ctx *gin.Context) {
	var user u.User

	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = easyjson.Unmarshal(body, &user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.uc.Login(&user)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.SetCookie("Authorization", token, 3600, "/", "", false, true)

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}
