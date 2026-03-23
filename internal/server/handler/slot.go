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

// GetAvailableSlots godoc
//
//	@Summary		Список доступных слотов
//	@Description	Возвращает доступные для бронирования слоты по переговорке и дате. Наиболее нагруженный эндпоинт.
//	@Description	Возвращает только слоты без активной брони и только будущие (start >= now).
//	@Description	Если у переговорки нет расписания — возвращает пустой список.
//	@Tags			Slots
//	@Produce		json
//	@Security		BearerAuth
//	@Param			room_id	path		string	true	"UUID переговорки"
//	@Param			date	query		string	true	"Дата в формате YYYY-MM-DD"	example:"2024-06-10"
//	@Success		200		{object}	models.ListSlotsResponse
//	@Failure		400		{object}	models.ErrorResponse400	"Отсутствует или некорректен параметр date"
//	@Failure		401		{object}	models.ErrorResponse400
//	@Failure		404		{object}	models.ErrorResponse400	"Переговорка не найдена"
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/rooms/{room_id}/slots/list [get]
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

	log.Info(c, "getting available slots", zap.String("roomId", roomId), zap.String("date", dateStr))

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

	resp := models.ListSlotsResponse{
		Slots: slotsInfo,
	}
	c.JSON(http.StatusOK, resp)
}

func parseDate(dateStr string) (time.Time, error) {
	layout := time.DateOnly

	return time.Parse(layout, dateStr)
}
