package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	middleware "github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/models"
	"go.uber.org/zap"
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
	log := logger.From(c)

	userId := c.GetString("userId")

	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error(c, "failed to bind JSON:", zap.Error(err))
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	if req.SlotId == "" {
		log.Error(c, "slotId is required")
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	booking, err := h.uc.CreateBookingWithConference(c.Request.Context(), userId, req.SlotId) // TODO: пока сделаем без ссылки на конференцию
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingNotFound):
			log.Error(c, "booking is not found:", zap.String("userId", userId), zap.Error(err))
			c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrSlotAlreadyBooked):
			log.Error(c, "slot already booked:", zap.String("userId", userId), zap.Error(err))
			c.JSON(400, errorResp("SLOT_ALREADY_BOOKED", "slot is already booked"))
		default:
			log.Error(c, "failed to create booking:", zap.String("userId", userId), zap.Error(err))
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
		CreatedAt:      booking.CreatedAt.Format(time.RFC3339),
	}
	c.JSON(http.StatusCreated, gin.H{
		"booking": resp,
	})
}

func (h *BookingHandler) ListUserBookings(c *gin.Context) {
	log := logger.From(c)

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		log.Error(c, "invalid page parameter:", zap.String("page", pageStr), zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		log.Error(c, "invalid pageSize parameter:", zap.String("page_size", pageSizeStr), zap.Error(err))
		c.JSON(http.StatusBadRequest, errorResp("INVALID_REQUEST", "invalid request"))
	}

	offset := (page - 1) * pageSize

	bookings, err := h.uc.GetAllBookings(c.Request.Context(), pageSize, offset)
	if err != nil {
		log.Error(c, "failed to get bookings:", zap.Error(err))
		c.JSON(500, errorResp("INTERNAL_ERROR", "internal server error"))

		return
	}

	totalCount, err := h.uc.GetTotalCount(c.Request.Context())
	if err != nil {
		log.Error(c, "failed to get total count of bookings:", zap.Error(err))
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
			CreatedAt:      booking.CreatedAt.Format(time.RFC3339),
		}
	}

	c.JSON(200, gin.H{
		"bookings": respBooking,
		"pagination": gin.H{
			"page":     page,
			"pageSize": pageSize,
			"total":    totalCount,
		},
	})
}

func (h *BookingHandler) ListMyBookings(c *gin.Context) {
	log := logger.From(c)

	userId := c.GetString("userId") // в api.yaml написано user_id я решил юзать userId, так как в коде уже используется такое имя для хранения id пользователя из токена

	bookings, err := h.uc.GetMyBookings(c.Request.Context(), userId)
	if err != nil {
		log.Error(c, "failed to get user bookings:", zap.String("userId", userId), zap.Error(err))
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
			CreatedAt:      booking.CreatedAt.Format(time.RFC3339),
		}
	}

	c.JSON(200, gin.H{
		"bookings": respBooking,
	})
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	log := logger.From(c)

	userId := c.GetString("userId")
	bookingId := c.Param("bookingId")

	if bookingId == "" {
		log.Error(c, "bookingId is required")
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	err := h.uc.CancelBooking(c.Request.Context(), userId, bookingId)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingNotFound):
			log.Error(c, "booking not found:", zap.String("bookingId", bookingId), zap.Error(err))
			c.JSON(http.StatusNotFound, errorResp("INVALID_REQUEST", "invalid request"))
		case errors.Is(err, domain.ErrForbidden):
			log.Error(c, "forbidden to cancel booking:", zap.String("bookingId", bookingId), zap.String("userId", userId), zap.Error(err))
			c.JSON(http.StatusForbidden, errorResp("FORBIDDEN", "cannot cancel another user's booking"))
		default:
			log.Error(c, "failed to cancel booking:", zap.String("bookingId", bookingId), zap.String("userId", userId), zap.Error(err))
			c.JSON(http.StatusInternalServerError, errorResp("INTERNAL_ERROR", "internal server error"))
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking cancelled successfully", // TODO: в api.yaml указано что возвращаем всю структуру с status: active, но я бы просто вернул message о удалении
	})
}
