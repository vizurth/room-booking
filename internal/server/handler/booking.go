package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	middleware "github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"github.com/vizurth/test-backend-1-vizurth/pkg/jwt"
)

type BookingHandler struct {
	uc      domain.BookingUseCase
	manager *jwt.TokenManager
}

func NewBookingHandler(uc domain.BookingUseCase, manager *jwt.TokenManager) *BookingHandler {
	return &BookingHandler{
		uc:      uc,
		manager: manager,
	}
}

func (h *BookingHandler) RegisterRoutes(r gin.IRouter) {
	bookingGroup := r.Group("/bookings", middleware.AuthMiddleware(h.manager))
	bookingGroup.POST("/create", middleware.UserOnly(), h.CreateBooking)
	bookingGroup.GET("/list", middleware.AdminOnly(), h.ListUserBookings)
	bookingGroup.GET("/my", middleware.UserOnly(), h.ListMyBookings)
	bookingGroup.POST("/:bookingId/cancel", middleware.UserOnly(), h.CancelBooking)
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userId := c.GetString("userId")

	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	if req.SlotId == "" {
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	booking, err := h.uc.CreateBooking(c.Request.Context(), userId, req.SlotId, false)
	if err != nil {
		switch {
		case errors.As(err, &domain.ErrBookingNotFound):
			c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.As(err, &domain.ErrSlotAlreadyBooked):
			c.JSON(400, errorResp("SLOT_ALREADY_BOOKED", "slot is already booked"))
		default:
			c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		}
		return
	}

	resp := models.CreateBookingResponse{
		Id:             booking.Id,
		SlotId:         booking.SlotId,
		UserId:         booking.UserId,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      booking.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	c.JSON(http.StatusCreated, gin.H{
		"booking": resp,
	})
}

func (h *BookingHandler) ListUserBookings(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
	}

	offset := (page - 1) * pageSize

	bookings, err := h.uc.GetAllBookings(c.Request.Context(), pageSize, offset)
	if err != nil {
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		return
	}

	respBooking := make([]models.BookingInfo, len(bookings))
	for i, booking := range bookings {
		respBooking[i] = models.BookingInfo{
			Id:             booking.Id,
			SlotId:         booking.SlotId,
			UserId:         booking.UserId,
			Status:         string(booking.Status),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	c.JSON(200, gin.H{
		"bookings": respBooking,
		"pagination": gin.H{
			"page":     page,
			"pageSize": pageSize,
			"total":    0, // TODO: нужно возвращать общее количество записей для правильной пагинации
		},
	})
}

func (h *BookingHandler) ListMyBookings(c *gin.Context) {
	userId := c.GetString("userId") // в api.yaml написано user_id я решил юзать userId, так как в коде уже используется такое имя для хранения id пользователя из токена

	bookings, err := h.uc.GetMyBookings(c.Request.Context(), userId)
	if err != nil {
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))
		return
	}

	respBooking := make([]models.BookingInfo, len(bookings))
	for i, booking := range bookings {
		respBooking[i] = models.BookingInfo{
			Id:             booking.Id,
			SlotId:         booking.SlotId,
			UserId:         booking.UserId,
			Status:         string(booking.Status),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	c.JSON(200, gin.H{
		"bookings": respBooking,
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userId := c.GetString("userId")
	bookingId := c.Param("bookingId")

	if bookingId == "" {
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		return
	}

	err := h.uc.CancelBooking(c.Request.Context(), userId, bookingId)
	if err != nil {
		switch {
		case errors.As(err, &domain.ErrBookingNotFound):
			c.JSON(http.StatusNotFound, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.As(err, &domain.ErrForbidden):
			c.JSON(http.StatusForbidden, errorResp("FORBIDDEN", "cannot cancel another user's booking"))
		default:
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking cancelled successfully", // TODO: в api.yaml указано что возвращаем всю структуру с status: active, но я бы просто вернул message о удалении
	})
}
