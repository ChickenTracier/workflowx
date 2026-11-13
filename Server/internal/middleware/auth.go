package middleware

import (
	"errors"
	"net/http"
	"strings"

	"wf-server/pkg/app"
	"wf-server/pkg/errcode"

	"wf-server/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Auth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
			c.Abort()
			return
		}

		token := authHeader
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token = strings.TrimPrefix(authHeader, authHeader[:7])
		}

		claims, err := authService.ParseToken(token)
		if err != nil {
			code := errcode.ErrorTokenInvalid
			if errors.Is(err, jwt.ErrTokenExpired) {
				code = errcode.ErrorTokenExpired
			}
			app.Error(c, http.StatusUnauthorized, code)
			c.Abort()
			return
		}

		user, err := authService.GetUserByID(claims.UserID)
		if err != nil {
			app.Error(c, http.StatusUnauthorized, errcode.ErrorUnauthorized)
			c.Abort()
			return
		}
		if user.IsBanned {
			app.Error(c, http.StatusForbidden, errcode.ErrorForbidden, "account is banned")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

func GetUserID(c *gin.Context) uint {
	id, _ := c.Get("user_id")
	if id == nil {
		return 0
	}
	return id.(uint)
}

func OptionalAuth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		token := authHeader
		if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			token = strings.TrimPrefix(authHeader, authHeader[:7])
		}

		claims, err := authService.ParseToken(token)
		if err != nil {
			c.Next()
			return
		}

		user, err := authService.GetUserByID(claims.UserID)
		if err != nil || user.IsBanned {
			c.Next()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}
