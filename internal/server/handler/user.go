package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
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
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Email == "" || req.Password == "" || (req.Role != "admin" && req.Role != "user") {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	user, err := h.uc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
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
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Email == "" || req.Password == "" {
		c.JSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	token, err := h.uc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			c.JSON(http.StatusUnauthorized, errorResp("INVALID_REQUEST", "invalid request"))
		default:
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
	var req models.DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Role != "admin" && req.Role != "user" {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	token, err := h.uc.DummyLogin(c.Request.Context(), req.Role)
	if err != nil {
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
