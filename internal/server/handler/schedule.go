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

const (
	daysAheadForSlotGeneration = 7
)

type ScheduleHandler struct {
	scheduleUc domain.ScheduleUseCase
	slotUc     domain.SlotUseCase
	manager    *jwt.TokenManager
}

func NewScheduleHandler(scheduleUc domain.ScheduleUseCase, slotUc domain.SlotUseCase, manager *jwt.TokenManager) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleUc: scheduleUc,
		slotUc:     slotUc,
		manager:    manager,
	}
}

func (h *ScheduleHandler) RegisterRoutes(r gin.IRouter) {
	scheduleGroup := r.Group("/rooms", middleware.AuthMiddleware(h.manager))
	scheduleGroup.POST("/:roomId/schedule/create", middleware.AdminOnly(), h.CreateSchedule)
}

// CreateSchedule godoc
//
//	@Summary		Создать расписание переговорки
//	@Description	Создаёт расписание для переговорки. Можно создать только один раз. Доступно только для admin.
//	@Description	После создания расписания система автоматически генерирует слоты на 14 дней вперёд.
//	@Description	daysOfWeek: 1=Пн, 2=Вт, 3=Ср, 4=Чт, 5=Пт, 6=Сб, 7=Вс
//	@Tags			Schedules
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			roomId	path		string							true	"UUID переговорки"
//	@Param			request	body		models.CreateScheduleRequest	true	"Данные расписания"
//	@Success		201		{object}	models.CreateScheduleResponseBody
//	@Failure		400		{object}	models.ErrorResponse400
//	@Failure		401		{object}	models.ErrorResponse400
//	@Failure		404		{object}	models.ErrorResponse400
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	log := logger.From(c)

	roomID := c.Param("roomId")
	var req models.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	if len(req.DaysOfWeek) == 0 {
		log.Error(c, "days of week cannot be empty")
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	for _, day := range req.DaysOfWeek {
		if day < 1 || day > 7 {
			log.Error(c, "invalid day of week:", zap.Int("day", day))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))

			return
		}
	}

	var days []time.Weekday
	for _, day := range req.DaysOfWeek {
		if day == 7 {
			days = append(days, time.Sunday)
		} else {
			days = append(days, time.Weekday(day))
		}
	}

	log.Info(c, "creating schedule for room:", zap.String("roomId", roomID), zap.Any("daysOfWeek", days), zap.String("startTime", req.StartTime), zap.String("endTime", req.EndTime))

	schedule, err := h.scheduleUc.CreateSchedule(c.Request.Context(), roomID, days, req.StartTime, req.EndTime)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRoomNotFound):
			log.Error(c, "room not found:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(http.StatusNotFound, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrScheduleAlreadyExists):
			log.Error(c, "schedule for this room already exists and cannot be changed:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
		default:
			log.Error(c, "failed to create schedule:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}

		return
	}

	genErr := h.slotUc.GenerateSlotsForRoom(c.Request.Context(), roomID, daysAheadForSlotGeneration)
	if genErr != nil {
		log.Error(c, "failed to generate slots:", zap.String("roomId", roomID), zap.Error(genErr))
	}

	var daysOfWeek []int
	for _, day := range schedule.DaysOfWeek {
		if day == time.Sunday {
			daysOfWeek = append(daysOfWeek, 7)
		} else {
			daysOfWeek = append(daysOfWeek, int(day))
		}
	}

	scheduleResp := models.CreateScheduleResponseBody{
		Schedule: models.CreateScheduleResponse{
			Id:         schedule.Id,
			RoomID:     schedule.RoomId,
			DaysOfWeek: daysOfWeek,
			StartTime:  schedule.StartTime.Format("15:04"),
			EndTime:    schedule.EndTime.Format("15:04"),
		},
	}

	c.JSON(http.StatusCreated, scheduleResp)
}
