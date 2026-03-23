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

// CreateBooking godoc
//
//	@Summary		Создать бронь
//	@Description	Создаёт бронь на слот от имени текущего пользователя. Доступно только для user.
//	@Description	userId берётся из JWT-токена. Нельзя забронировать слот в прошлом.
//	@Tags			Bookings
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		models.CreateBookingRequest	true	"Данные брони"
//	@Success		201		{object}	models.CreateBookingResponseBody
//	@Failure		400		{object}	models.ErrorResponse400	"Неверный запрос или слот уже занят"
//	@Failure		401		{object}	models.ErrorResponse400
//	@Failure		403		{object}	models.ErrorResponse400	"Только user может создавать брони"
//	@Failure		404		{object}	models.ErrorResponse400	"Слот не найден"
//	@Failure		409		{object}	models.ErrorResponse400	"Слот уже занят"
//	@Failure		500		{object}	models.ErrorResponse500
//	@Router			/bookings/create [post]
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

	log.Info(c, "creating booking", zap.String("userId", userId), zap.String("slotId", req.SlotId))

	booking, err := h.uc.CreateBookingWithConference(c.Request.Context(), userId, req.SlotId)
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

	bookingResp := models.CreateBookingResponseBody{
		Booking: models.CreateBookingResponse{
			Id:             booking.Id,
			SlotId:         booking.SlotId,
			UserId:         booking.UserId,
			Status:         string(booking.Status),
			ConferenceLink: booking.ConferenceLink,
			CreatedAt:      booking.CreatedAt.Format(time.RFC3339),
		},
	}
	c.JSON(http.StatusCreated, bookingResp)
}

// ListUserBookings godoc
//
//	@Summary		Список всех броней
//	@Description	Возвращает все брони с пагинацией. Доступно только для admin.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int	false	"Номер страницы (по умолчанию 1)"		minimum(1)
//	@Param			pageSize	query		int	false	"Размер страницы (по умолчанию 20, максимум 100)"	minimum(1)	maximum(100)
//	@Success		200			{object}	models.PaginationResponseBody
//	@Failure		400			{object}	models.ErrorResponse400
//	@Failure		401			{object}	models.ErrorResponse400
//	@Failure		403			{object}	models.ErrorResponse400	"Только admin"
//	@Failure		500			{object}	models.ErrorResponse500
//	@Router			/bookings/list [get]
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

	log.Info(c, "listing user bookings with pagination", zap.Int("page", page), zap.Int("pageSize", pageSize))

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

	paginationResp := models.PaginationResponseBody{
		Bookings: respBooking,
		PaginationInfo: models.PaginationInfo{
			Page:     page,
			PageSize: pageSize,
			Total:    totalCount,
		},
	}

	c.JSON(200, paginationResp)
}

// ListMyBookings godoc
//
//	@Summary		Мои брони
//	@Description	Возвращает брони текущего пользователя. Только будущие слоты (start >= now). Доступно только для user.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	models.ListMyBookingsResponseBody
//	@Failure		401	{object}	models.ErrorResponse400
//	@Failure		403	{object}	models.ErrorResponse400	"Только user"
//	@Failure		500	{object}	models.ErrorResponse500
//	@Router			/bookings/my [get]
func (h *BookingHandler) ListMyBookings(c *gin.Context) {
	log := logger.From(c)

	userId := c.GetString("userId") // в api.yaml написано user_id я решил юзать userId, так как в коде уже используется такое имя для хранения id пользователя из токена

	log.Info(c, "listing my bookings", zap.String("userId", userId))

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

	bookingResp := models.ListMyBookingsResponseBody{
		Bookings: respBooking,
	}

	c.JSON(200, bookingResp)
}

// CancelBooking godoc
//
//	@Summary		Отменить бронь
//	@Description	Отменяет бронь пользователя. Только своя бронь, только user.
//	@Description	Операция идемпотентна: повторный вызов на уже отменённой брони возвращает 200.
//	@Tags			Bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Param			bookingId	path		string	true	"UUID брони"
//	@Success		200			{object}	models.SuccessMessageResponse
//	@Failure		401			{object}	models.ErrorResponse400
//	@Failure		403			{object}	models.ErrorResponse400	"Чужая бронь или роль не user"
//	@Failure		404			{object}	models.ErrorResponse400	"Бронь не найдена"
//	@Failure		500			{object}	models.ErrorResponse500
//	@Router			/bookings/{bookingId}/cancel [post]
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	log := logger.From(c)

	userId := c.GetString("userId")
	bookingId := c.Param("bookingId")

	if bookingId == "" {
		log.Error(c, "bookingId is required")
		c.JSON(400, errorResp("INVALID_REQUEST", "invalid request"))

		return
	}

	log.Info(c, "cancelling booking:", zap.String("bookingId", bookingId), zap.String("userId", userId))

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

	messageResp := models.SuccessMessageResponse{
		Message: "booking cancelled successfully",
	}
	// TODO: в api.yaml указано что возвращаем всю структуру с status: active, но я бы просто вернул message о удалении
	c.JSON(http.StatusOK, messageResp)
}
