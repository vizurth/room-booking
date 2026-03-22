package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	myjwt "github.com/vizurth/test-backend-1-vizurth/internal/jwt"
)

const (
	ContextUserID = "userId"
	ContextRole   = "role"
)

type JwtClaims struct {
	UserID string `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func AuthMiddleware(manager *myjwt.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := manager.ParseToken(tokenStr)
		if err != nil || claims.UserID == "" || claims.Role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)

		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextRole)
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, errorResp("INVALID_REQUEST", "invalid request"))
			return
		}
		c.Next()
	}
}

func UserOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextRole)
		if role != "user" {
			c.AbortWithStatusJSON(http.StatusForbidden, errorResp("INVALID_REQUEST", "invalid request"))
			return
		}
		c.Next()
	}
}

func errorResp(code, message string) gin.H {
	return gin.H{"error": gin.H{
		"code":    code,
		"message": message,
	}}
}
