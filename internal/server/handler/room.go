package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	middleware "github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"go.uber.org/zap"
)

type RoomHandler struct {
	uc      domain.RoomUseCase
	manager *jwt.TokenManager
}

func NewRoomHandler(uc domain.RoomUseCase, manager *jwt.TokenManager) *RoomHandler {
	return &RoomHandler{
		uc:      uc,
		manager: manager,
	}
}

func (h *RoomHandler) RegisterRoutes(r gin.IRouter) {
	roomGroup := r.Group("/rooms", middleware.AuthMiddleware(h.manager))
	roomGroup.GET("/list", h.ListRooms)
	roomGroup.POST("/create", middleware.AdminOnly(), h.CreateRoom)
}

func (h *RoomHandler) ListRooms(c *gin.Context) {
	log := logger.From(c)

	rooms, err := h.uc.GetAllRooms(c)
	if err != nil {
		log.Error(c, "failed to get rooms:", zap.Error(err))
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))

		return
	}

	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

func (h *RoomHandler) CreateRoom(c *gin.Context) {
	log := logger.From(c)

	var req models.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	if req.Name == "" || req.Capacity <= 0 {
		log.Error(c, "name is required and capacity must be greater than 0")
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	room, err := h.uc.CreateRoom(c.Request.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRoomAlreadyExists):
			log.Error(c, "room with this name already exists:", zap.Error(err))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrInvalidRoomName):
			log.Error(c, "invalid room name:", zap.Error(err))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrInvalidCapacity):
			log.Error(c, "invalid room capacity:", zap.Error(err))
		default:
			log.Error(c, "failed to create room:", zap.Error(err))
			c.JSON(http.StatusBadRequest, errorResp("INTERNAL_ERROR", "internal server error"))
		}

		return
	}

	resp := models.CreateRoomResponse{
		ID:          room.Id,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt.Format(time.RFC3339),
	}
	c.JSON(http.StatusCreated, gin.H{"room": resp})
}
