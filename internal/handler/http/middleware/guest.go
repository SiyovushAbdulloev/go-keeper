// Package middleware содержит функции-middlewares для Gin.
package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// Guest запрещает доступ аутентифицированным пользователям
// (используется, например, на /login и /register).
func Guest() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token != "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "already authenticated"})
			return
		}

		c.Next()
	}
}
