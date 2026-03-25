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

// ListRooms godoc
//
//	@Summary		Список переговорок
//	@Description	Возвращает список всех переговорок. Доступно для admin и user.
//	@Tags			Rooms
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	models.ListRoomsResponse
//	@Failure		401	{object}	models.ErrorResponse400
//	@Failure		500	{object}	models.ErrorResponse500
//	@Router			/rooms/list [get]
func (h *RoomHandler) ListRooms(c *gin.Context) {
	log := logger.From(c)

	log.Info(c, "listing rooms", zap.String("role", c.Param("role")))

	rooms, err := h.uc.GetAllRooms(c.Request.Context())
	if err != nil {
		log.Error(c, "failed to get rooms:", zap.Error(err))
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))

		return
	}

	roomsList := make([]models.RoomInfo, len(rooms))
	for i, room := range rooms {
		roomsList[i] = models.RoomInfo{
			Id:          room.Id,
			Name:        room.Name,
			Description: room.Description,
			Capacity:    room.Capacity,
			CreatedAt:   room.CreatedAt.Format(time.RFC3339),
		}
	}

	roomsResponse := models.ListRoomsResponse{
		Rooms: roomsList,
	}
	c.JSON(http.StatusOK, roomsResponse)
}

// CreateRoom godoc
//
//	@Summary		Создать переговорку
//	@Description	Создаёт новую переговорку. Доступно только для admin.
//	@Tags			Rooms
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		models.CreateRoomRequest	true	"Данные переговорки"
//	@Success		201		{object}	models.CreateRoomResponseBody
//	@Failure		400		{object}	models.ErrorResponse400
//	@Failure		401		{object}	models.ErrorResponse400
//	@Failure		403		{object}	models.ErrorResponse400
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/rooms/create [post]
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

	log.Info(c, "creating room:", zap.String("name", req.Name), zap.Int("capacity", req.Capacity))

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
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to create room:", zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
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

	roomResp := models.CreateRoomResponseBody{
		Room: resp,
	}

	c.JSON(http.StatusCreated, roomResp)
}
