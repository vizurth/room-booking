package models

// Auth.

// RegisterRequest запрос на регистрацию пользователя.
type RegisterRequest struct {
	Email    string `json:"email"    example:"user@example.com"`
	Password string `json:"password" example:"secret123"`
	Role     string `json:"role"     example:"user" enums:"admin,user"`
}

// RegisterResponse ответ после успешной регистрации.
type RegisterResponse struct {
	ID        string `json:"id"        example:"550e8400-e29b-41d4-a716-446655440000"`
	Email     string `json:"email"     example:"user@example.com"`
	Role      string `json:"role"      example:"user"`
	CreatedAt string `json:"createdAt" example:"2024-06-10T09:00:00Z"`
}

// RegisterResponseBody обёртка для ответа с данными пользователя.
type RegisterResponseBody struct {
	User RegisterResponse `json:"user"`
}

// LoginRequest запрос на авторизацию.
type LoginRequest struct {
	Email    string `json:"email"    example:"user@example.com"`
	Password string `json:"password" example:"secret123"`
}

// LoginResponse ответ с JWT токеном.
type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// DummyLoginRequest запрос на получение тестового токена.
type DummyLoginRequest struct {
	Role string `json:"role" example:"user" enums:"admin,user"`
}

// DummyLoginResponse ответ с тестовым JWT токеном.
type DummyLoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// Rooms.

// CreateRoomRequest запрос на создание переговорки.
type CreateRoomRequest struct {
	Name        string `json:"name"        example:"Loft"`
	Description string `json:"description" example:"Маленькая переговорка"`
	Capacity    int    `json:"capacity"    example:"4"`
}

// CreateRoomResponse ответ после создания переговорки.
type CreateRoomResponse struct {
	ID          string `json:"id"          example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string `json:"name"        example:"Loft"`
	Description string `json:"description" example:"Маленькая переговорка"`
	Capacity    int    `json:"capacity"    example:"4"`
	CreatedAt   string `json:"createdAt"   example:"2024-06-10T09:00:00Z"`
}

// CreateRoomResponseBody обёртка для ответа с данными переговорки.
type CreateRoomResponseBody struct {
	Room CreateRoomResponse `json:"room"`
}

type RoomInfo struct {
	Id          string `json:"id"          example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string `json:"name"        example:"Loft"`
	Description string `json:"description" example:"Маленькая переговорка"`
	Capacity    int    `json:"capacity"    example:"4"`
	CreatedAt   string `json:"createdAt"   example:"2024-06-10T09:00:00Z"`
}

type ListRoomsResponse struct {
	Rooms []RoomInfo `json:"rooms"`
}

// Schedule.

// CreateScheduleRequest запрос на создание расписания.
type CreateScheduleRequest struct {
	DaysOfWeek []int  `json:"daysOfWeek" example:"1,2,3,4,5"`
	StartTime  string `json:"startTime"  example:"09:00"`
	EndTime    string `json:"endTime"    example:"18:00"`
}

// CreateScheduleResponse ответ после создания расписания.
type CreateScheduleResponse struct {
	Id         string `json:"id"          example:"550e8400-e29b-41d4-a716-446655440000"`
	RoomID     string `json:"roomId"      example:"550e8400-e29b-41d4-a716-446655440001"`
	DaysOfWeek []int  `json:"daysOfWeek"  example:"1,2,3,4,5"`
	StartTime  string `json:"startTime"   example:"09:00"`
	EndTime    string `json:"endTime"     example:"18:00"`
}

// CreateScheduleResponseBody обёртка для ответа с данными расписания.
type CreateScheduleResponseBody struct {
	Schedule CreateScheduleResponse `json:"schedule"`
}

// Slots.

// SlotInfo информация о слоте.
type SlotInfo struct {
	Id        string `json:"id"        example:"550e8400-e29b-41d4-a716-446655440000"`
	RoomId    string `json:"roomId"    example:"550e8400-e29b-41d4-a716-446655440001"`
	StartTime string `json:"startTime" example:"2024-06-10T09:00:00Z"`
	EndTime   string `json:"endTime"   example:"2024-06-10T09:30:00Z"`
}

type ListSlotsResponse struct {
	Slots []SlotInfo `json:"slots"`
}

// Bookings.

// CreateBookingRequest запрос на создание брони.
type CreateBookingRequest struct {
	SlotId               string `json:"slotId"               example:"550e8400-e29b-41d4-a716-446655440000"`
	CreateConferenceLink bool   `json:"createConferenceLink" example:"false"`
}

// CreateBookingResponse ответ после создания брони.
type CreateBookingResponse struct {
	Id             string `json:"id"                       example:"550e8400-e29b-41d4-a716-446655440000"`
	SlotId         string `json:"slotId"                   example:"550e8400-e29b-41d4-a716-446655440001"`
	UserId         string `json:"userId"                   example:"550e8400-e29b-41d4-a716-446655440002"`
	Status         string `json:"status"                   example:"active"`
	ConferenceLink string `json:"conferenceLink,omitempty" example:"https://meet.example.com/abc"`
	CreatedAt      string `json:"createdAt"                example:"2024-06-10T09:00:00Z"`
}

type CreateBookingResponseBody struct {
	Booking CreateBookingResponse `json:"booking"`
}

// BookingInfo информация о брони.
type BookingInfo struct {
	Id             string `json:"id"                       example:"550e8400-e29b-41d4-a716-446655440000"`
	SlotId         string `json:"slotId"                   example:"550e8400-e29b-41d4-a716-446655440001"`
	UserId         string `json:"userId"                   example:"550e8400-e29b-41d4-a716-446655440002"`
	Status         string `json:"status"                   example:"active"`
	ConferenceLink string `json:"conferenceLink,omitempty" example:"https://meet.example.com/abc"`
	CreatedAt      string `json:"createdAt"                example:"2024-06-10T09:00:00Z"`
}

type PaginationResponseBody struct {
	Bookings       []BookingInfo  `json:"bookings"`
	PaginationInfo PaginationInfo `json:"pagination"`
}

type PaginationInfo struct {
	Page     int `json:"page" example:"1"`
	PageSize int `json:"pageSize" example:"10"`
	Total    int `json:"total" example:"1"`
}

type ListMyBookingsResponseBody struct {
	Bookings []BookingInfo `json:"bookings"`
}

type SuccessMessageResponse struct {
	Message string `json:"message" example:"booking cancelled successfully"`
}

// ErrorDetail детали ошибки.
type ErrorRequest struct {
	Code    string `json:"code"    example:"INVALID_REQUEST"`
	Message string `json:"message" example:"invalid request"`
}

type ErrorInternal struct {
	Code    string `json:"code"    example:"INTERNAL_ERROR"`
	Message string `json:"message" example:"internal server error"`
}

// ErrorResponse стандартный ответ с ошибкой.
type ErrorResponse400 struct {
	Error ErrorRequest `json:"error"`
}

type ErrorResponse500 struct {
	Error ErrorInternal `json:"error"`
}
