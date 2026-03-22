package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"go.uber.org/zap"
)

type UserHandler struct {
	uc domain.UserUseCase
}

func NewUserHandler(uc domain.UserUseCase) *UserHandler {
	return &UserHandler{
		uc: uc,
	}
}

func (h *UserHandler) RegisterRoutes(r gin.IRouter) {
	authGroup := r.Group("/")
	authGroup.POST("/register", h.Register)
	authGroup.POST("/login", h.Login)
	authGroup.POST("/dummyLogin", h.DummyLogin)
}

func (h *UserHandler) Register(c *gin.Context) {
	log := logger.GetLoggerFromCtx(c)

	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Email == "" || req.Password == "" || (req.Role != "admin" && req.Role != "user") {
		log.Error(c, "email or password or role is required")
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	user, err := h.uc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			log.Error(c, "user with this email already exists:", zap.String("email", req.Email))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to register user:", zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}
		return
	}

	resp := models.RegisterResponse{
		ID:        user.Id,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.RegisteredAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	c.JSON(http.StatusCreated, gin.H{"user": resp})
}

func (h *UserHandler) Login(c *gin.Context) {
	log := logger.GetLoggerFromCtx(c)

	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Email == "" || req.Password == "" {
		log.Error(c, "email or password is required")
		c.JSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	token, err := h.uc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			log.Error(c, "user not found:", zap.String("email", req.Email))
			c.JSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to login user:", zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}
		return
	}

	resp := models.LoginResponse{
		Token: token,
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) DummyLogin(c *gin.Context) {
	fmt.Println("DummyLogin called")
	log := logger.GetLoggerFromCtx(c)

	var req models.DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Role != "admin" && req.Role != "user" {
		log.Error(c, "invalid role:", zap.String("role", req.Role))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	token, err := h.uc.DummyLogin(c.Request.Context(), req.Role)
	if err != nil {
		log.Error(c, "failed to dummy login user:", zap.Error(err))
		c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		return
	}

	resp := models.DummyLoginResponse{
		Token: token,
	}
	c.JSON(http.StatusOK, resp)
}

func errorResp(code, message string) gin.H {
	return gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	}
}
