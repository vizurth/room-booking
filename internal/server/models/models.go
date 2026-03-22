package models

// Auth.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type RegisterResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type DummyLoginResponse struct {
	Token string `json:"token"`
}

// Rooms.
type CreateRoomRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
}

type CreateRoomResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
	CreatedAt   string `json:"createdAt"`
}

// Schedule.
type CreateScheduleRequest struct {
	// Тут было сказано добавлять еще id самого расписания, но я его буду генерировать в usecase
	// TODO: сделаем startTime и endTime типом time.Time, а не string, чтобы не парсить их в usecaseку
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}
type CreateScheduleResponse struct {
	Id         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

// Slots.
type SlotInfo struct {
	Id        string `json:"id"`
	RoomId    string `json:"roomId"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

// Bookings.
type CreateBookingRequest struct {
	SlotId               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	Id             string `json:"id"`
	SlotId         string `json:"slotId"`
	UserId         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink,omitempty"`
	CreatedAt      string `json:"createdAt"`
}

type BookingInfo struct {
	Id             string `json:"id"`
	SlotId         string `json:"slotId"`
	UserId         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink,omitempty"`
	CreatedAt      string `json:"createdAt"`
}
