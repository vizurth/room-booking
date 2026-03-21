package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	middleware "github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"github.com/vizurth/test-backend-1-vizurth/pkg/jwt"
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
	// TODO: в README.md указать что в req не пишем roomId, потому что оно и так берется из ссылки и то что сами генерируем id расписания
	roomID := c.Param("roomId")
	var req models.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if len(req.DaysOfWeek) == 0 {
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	for _, day := range req.DaysOfWeek {
		if day < 1 || day > 7 {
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
			c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.As(err, &domain.ErrScheduleAlreadyExists):
			c.JSON(400, errorResp("SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed"))
		default:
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
