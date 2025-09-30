package middleware

import (
	"github.com/SiyovushAbdulloev/gopher_keeper/internal/repository"
	jwt2 "github.com/SiyovushAbdulloev/gopher_keeper/pkg/utils/jwt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

// Authenticate проверяет cookie Authorization (JWT),
// извлекает пользователя и кладёт его в контекст Gin под ключом "user".
func Authenticate(secret string, repository repository.AuthRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("Authorization")
		if err != nil || tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		tokenString = strings.TrimSpace(tokenString)
		userID := jwt2.CheckJWT(tokenString, secret)

		if userID == -1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "wrong jwt token"})
			return
		}

		user, err := repository.GetUserByID(userID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		c.Set("user", user)

		c.Next()
	}
}
