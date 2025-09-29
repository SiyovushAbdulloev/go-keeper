package userIdFromCtx

import (
	uentity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/user"
	"github.com/gin-gonic/gin"
)

func UserIDFromCtx(c *gin.Context) (int64, bool) {
	if v, ok := c.Get("user"); ok && v != nil {
		if u, ok := v.(*uentity.User); ok {
			return int64(u.ID), true
		}
	}
	return 0, false
}
