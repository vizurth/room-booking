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

type SlotHandler struct {
	uc      domain.SlotUseCase
	manager *jwt.TokenManager
}

func NewSlotHandler(uc domain.SlotUseCase, manager *jwt.TokenManager) *SlotHandler {
	return &SlotHandler{
		uc:      uc,
		manager: manager,
	}
}

func (h *SlotHandler) RegisterRoutes(r gin.IRouter) {
	slotGroup := r.Group("/rooms", middleware.AuthMiddleware(h.manager))
	slotGroup.GET("/:room_id/slots/list", h.GetAvailableSlots)
}

func (h *SlotHandler) GetAvailableSlots(c *gin.Context) {
	log := logger.From(c)

	roomId := c.Param("room_id")
	dateStr := c.Query("date")
	if dateStr == "" {
		log.Error(c, "date query parameter is required")
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	date, err := parseDate(dateStr)
	if err != nil {
		log.Error(c, "invalid date format:", zap.Error(err))
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	slots, err := h.uc.GetAvailableSlots(c.Request.Context(), roomId, date)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrSlotNotFound):
			log.Error(c, "slot not found", zap.Error(err))
			c.JSON(http.StatusNotFound, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to get available slots", zap.Error(err))
			c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		}

		return
	}
	var slotsInfo []models.SlotInfo
	for _, slot := range slots {
		slotsInfo = append(slotsInfo, models.SlotInfo{
			Id:        slot.Id,
			RoomId:    slot.RoomId,
			StartTime: slot.StartTime.Format(time.RFC3339),
			EndTime:   slot.EndTime.Format(time.RFC3339),
		})
	}

	if len(slotsInfo) == 0 {
		slotsInfo = []models.SlotInfo{}
	}
	c.JSON(http.StatusOK, gin.H{"slots": slotsInfo})
}

func parseDate(dateStr string) (time.Time, error) {
	layout := time.DateOnly

	return time.Parse(layout, dateStr)
}
