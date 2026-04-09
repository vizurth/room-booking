package handler

import (
	"errors"
	"net/http"
	"time"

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

// Register godoc
//
//	@Summary		Регистрация пользователя
//	@Description	Создаёт нового пользователя. Дополнительное задание — необязательно.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		models.RegisterRequest	true	"Данные пользователя"
//	@Success		201		{object}	models.RegisterResponseBody
//	@Failure		400		{object}	models.ErrorResponse400
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	log := logger.From(c)

	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	if req.Email == "" || req.Password == "" {
		log.Error(c, "email and password are required")
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	user, err := h.uc.Register(c.Request.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			log.Error(c, "user with this email already exists:", zap.String("email", req.Email))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrInvalidRole):
			log.Error(c, "invalid role:", zap.String("role", req.Role))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to register user:", zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}

		return
	}
	log.Info(c, "registering user:", zap.String("email", req.Email), zap.String("role", req.Role))

	userResp := models.RegisterResponseBody{
		User: models.RegisterResponse{
			ID:        user.Id,
			Email:     user.Email,
			Role:      string(user.Role),
			CreatedAt: user.RegisteredAt.Format(time.RFC3339),
		},
	}
	c.JSON(http.StatusCreated, userResp)
}

// Login godoc
//
//	@Summary		Авторизация по email и паролю
//	@Description	Авторизует пользователя и возвращает JWT. Дополнительное задание — необязательно.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		models.LoginRequest	true	"Учётные данные"
//	@Success		200		{object}	models.LoginResponse
//	@Failure		400		{object}	models.ErrorResponse400
//	@Failure		401		{object}	models.ErrorResponse400
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	log := logger.From(c)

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

	log.Info(c, "logging in:", zap.String("email", req.Email))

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

// DummyLogin godoc
//
//	@Summary		Получить тестовый JWT по роли
//	@Description	Выдаёт тестовый JWT для указанной роли (admin / user). Обязательный эндпоинт.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		models.DummyLoginRequest	true	"Роль пользователя"
//	@Success		200		{object}	models.DummyLoginResponse
//	@Failure		400		{object}	models.ErrorResponse400
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/dummyLogin [post]
func (h *UserHandler) DummyLogin(c *gin.Context) {
	log := logger.From(c)

	var req models.DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	log.Info(c, "dummy logging in:", zap.String("role", req.Role))

	token, err := h.uc.DummyLogin(c.Request.Context(), req.Role)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRole):
			log.Error(c, "invalid role:", zap.String("role", req.Role))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to dummy login user:", zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}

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
