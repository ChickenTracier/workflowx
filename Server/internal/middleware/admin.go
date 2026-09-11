package middleware

import (
	"net/http"

	"wf-server/internal/repository"
	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"github.com/gin-gonic/gin"
)

func AdminOnly(userRepo *repository.UserRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == 0 {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
			c.Abort()
			return
		}

		user, err := userRepo.FindByID(userID)
		if err != nil {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
			c.Abort()
			return
		}

		if user.Role != "admin" {
			app.Error(c, http.StatusForbidden, errcode.ErrorForbidden)
			c.Abort()
			return
		}

		c.Next()
	}
}
