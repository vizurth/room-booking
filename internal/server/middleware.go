package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	myjwt "github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"go.uber.org/zap"
)

const (
	ContextUserID = "userId"
	ContextRole   = "role"
)

// TokenParser определяет контракт для парсинга JWT, используемый middleware и хендлерами.
type TokenParser interface {
	ParseToken(tokenString string) (*myjwt.CustomClaims, error)
}

func AuthMiddleware(manager TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.From(c)
		authHeader := c.Request.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			log.Info(c, "missing or invalid Authorization header")
			c.AbortWithStatusJSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))

			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := manager.ParseToken(tokenStr)
		if err != nil || claims.UserID == "" || claims.Role == "" {
			log.Info(c, "invalid token:", zap.Error(err))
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
		log := logger.From(c)
		role := c.GetString(ContextRole)
		if role != string(domain.RoleAdmin) {
			log.Info(c, "role is not admin")
			c.AbortWithStatusJSON(http.StatusForbidden, errorResp("INVALID_REQUEST", "invalid request"))

			return
		}
		c.Next()
	}
}

func UserOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.From(c)
		role := c.GetString(ContextRole)
		if role != string(domain.RoleUser) {
			log.Info(c, "role is not user")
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

func RequestContext(ctx context.Context, log *logger.Logger) gin.HandlerFunc {
	log.Info(ctx, "request context middleware initialized")

	return func(c *gin.Context) {
		rid := uuid.NewString()
		logCtx := logger.WithRequestID(c.Request.Context(), rid)
		logCtx = logger.With(logCtx, log)
		c.Request = c.Request.WithContext(logCtx)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}
