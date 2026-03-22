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

type ScheduleHandler struct {
	uc      domain.ScheduleUseCase
	manager *jwt.TokenManager
}

func NewScheduleHandler(uc domain.ScheduleUseCase, manager *jwt.TokenManager) *ScheduleHandler {
	return &ScheduleHandler{
		uc:      uc,
		manager: manager,
	}
}

func (h *ScheduleHandler) RegisterRoutes(r gin.IRouter) {
	scheduleGroup := r.Group("/rooms", middleware.AuthMiddleware(h.manager))
	scheduleGroup.POST("/:roomId/schedule/create", middleware.AdminOnly(), h.CreateSchedule)
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	log := logger.GetLoggerFromCtx(c)

	// TODO: в README.md указать что в req не пишем roomId, потому что оно и так берется из ссылки и то что сами генерируем id расписания
	roomID := c.Param("roomId")
	var req models.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if len(req.DaysOfWeek) == 0 {
		log.Error(c, "days of week cannot be empty")
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	for _, day := range req.DaysOfWeek {
		if day < 1 || day > 7 {
			log.Error(c, "invalid day of week:", zap.Int("day", day))
			c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
			return
		}
	}

	var days []time.Weekday
	for _, day := range req.DaysOfWeek {
		days = append(days, time.Weekday(day))
	}
	// TODO: Поменять time.Time на string
	schedule, err := h.uc.CreateSchedule(c.Request.Context(), roomID, days, req.StartTime, req.EndTime)
	if err != nil {
		switch {
		case errors.As(err, &domain.ErrRoomNotFound):
			log.Error(c, "room not found:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.As(err, &domain.ErrScheduleAlreadyExists):
			log.Error(c, "schedule for this room already exists and cannot be changed:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(400, errorResp("SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed"))
		default:
			log.Error(c, "failed to create schedule:", zap.String("roomId", roomID), zap.Error(err))
			c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		}
		return
	}

	var daysOfWeek []int
	for _, day := range schedule.DaysOfWeek {
		daysOfWeek = append(daysOfWeek, int(day)+1)
	}

	resp := models.CreateScheduleResponse{
		Id:         schedule.Id,
		RoomID:     schedule.RoomId,
		DaysOfWeek: daysOfWeek,
		StartTime:  schedule.StartTime.Format("2006-01-02T15:04:05Z07:00"),
		EndTime:    schedule.EndTime.Format("2006-01-02T15:04:05Z07:00"),
	}
	c.JSON(http.StatusCreated, gin.H{"schedule": resp})
}
