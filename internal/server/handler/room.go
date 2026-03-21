package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	middleware "github.com/vizurth/test-backend-1-vizurth/internal/server"

	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"github.com/vizurth/test-backend-1-vizurth/pkg/jwt"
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
	rooms, err := h.uc.GetAllRooms(c)
	if err != nil {
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}
func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var req models.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.Name == "" || req.Capacity <= 0 {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	room, err := h.uc.CreateRoom(c.Request.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		return
	}

	resp := models.CreateRoomResponse{
		ID:          room.Id,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   room.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	c.JSON(http.StatusCreated, gin.H{"room": resp})
}
