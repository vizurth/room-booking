package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository"
)

// adminUserID и userUserID — фиксированные UUID для dummyLogin (как в ТЗ).
// Должны совпадать с теми, что возвращает /dummyLogin хендлер.
const (
	adminUserID = "00000000-0000-0000-0000-000000000001"
	userUserID  = "00000000-0000-0000-0000-000000000002"

	slotDuration = 30 * time.Minute
	horizonDays  = 30 // генерируем слоты на N дней вперёд
)

func main() {
	ctx := context.Background()

	cfg, err := config.New()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	cfg.Postgres.Host = "localhost" // Переопределяем хост для локального запуска

	pool, err := repository.NewPool(ctx, cfg.Postgres)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("connected to database")

	steps := []struct {
		name string
		fn   func(context.Context, *pgxpool.Pool) error
	}{
		{"users", seedUsers},
		{"rooms", seedRooms},
		{"schedules", seedSchedules},
		{"slots", seedSlots},
	}

	for _, step := range steps {
		if err = step.fn(ctx, pool); err != nil {
			log.Fatalf("seed %s: %v", step.name, err)
		}
	}

	log.Println("seed completed successfully")
}

func seedUsers(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("seeding users...")

	users := []struct {
		id           string
		email        string
		passwordHash string
		role         string
	}{
		{
			id:           adminUserID,
			email:        "admin@example.com",
			passwordHash: "$2a$10$placeholder_admin_hash",
			role:         "admin",
		},
		{
			id:           userUserID,
			email:        "user@example.com",
			passwordHash: "$2a$10$placeholder_user_hash",
			role:         "user",
		},
	}

	for _, u := range users {
		_, err := pool.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, role)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO NOTHING
		`, u.id, u.email, u.passwordHash, u.role)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", u.email, err)
		}
	}

	log.Printf("seeded %d users", len(users))

	return nil
}

func seedRooms(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("seeding rooms...")

	rooms := []struct {
		name        string
		capacity    int
		description string
	}{
		{"Loft", 4, "Маленькая переговорка на 4 человека"},
		{"Panorama", 10, "Большой зал с видом на город"},
		{"Focus", 6, "Переговорка для сосредоточенной работы"},
		{"Boardroom", 20, "Зал совета директоров"},
		{"Phone Booth", 1, "Кабинка для звонков"},
	}

	for _, r := range rooms {
		_, err := pool.Exec(ctx, `
			INSERT INTO rooms (id, name, capacity, description)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (name) DO NOTHING
		`, uuid.New().String(), r.name, r.capacity, r.description)
		if err != nil {
			return fmt.Errorf("insert room %s: %w", r.name, err)
		}
	}

	log.Printf("seeded %d rooms", len(rooms))

	return nil
}

func seedSchedules(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("seeding schedules...")

	rows, err := pool.Query(ctx, `SELECT id FROM rooms`)
	if err != nil {
		return fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	var roomIDs []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return fmt.Errorf("scan room id: %w", err)
		}
		roomIDs = append(roomIDs, id)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("rooms rows: %w", err)
	}

	// Рабочая неделя: пн(1)–пт(5) в нотации Go time.Weekday
	workdays := []int16{1, 2, 3, 4, 5}

	inserted := 0
	for _, roomID := range roomIDs {
		_, err = pool.Exec(ctx, `
			INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
			VALUES ($1, $2, $3, $4::time, $5::time)
			ON CONFLICT (room_id) DO NOTHING
		`, uuid.New().String(), roomID, workdays, "09:00", "18:00")
		if err != nil {
			return fmt.Errorf("insert schedule for room %s: %w", roomID, err)
		}
		inserted++
	}

	log.Printf("seeded %d schedules", inserted)

	return nil
}

func seedSlots(ctx context.Context, pool *pgxpool.Pool) error {
	log.Printf("seeding slots for next %d days...", horizonDays)

	type scheduleRow struct {
		roomID     string
		daysOfWeek []int16
		startTime  time.Time
		endTime    time.Time
	}

	rows, err := pool.Query(ctx, `
		SELECT room_id, days_of_week, start_time, end_time
		FROM schedules
	`)
	if err != nil {
		return fmt.Errorf("query schedules: %w", err)
	}
	defer rows.Close()

	var schedules []scheduleRow
	for rows.Next() {
		var s scheduleRow
		if err = rows.Scan(&s.roomID, &s.daysOfWeek, &s.startTime, &s.endTime); err != nil {
			return fmt.Errorf("scan schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("schedules rows: %w", err)
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	totalSlots := 0

	for _, s := range schedules {
		allowedDays := make(map[time.Weekday]bool, len(s.daysOfWeek))
		for _, d := range s.daysOfWeek {
			allowedDays[time.Weekday(d)] = true
		}

		for i := 0; i < horizonDays; i++ {
			day := today.AddDate(0, 0, i)
			if !allowedDays[day.Weekday()] {
				continue
			}

			slots := buildDaySlots(s.roomID, day, s.startTime, s.endTime)
			if err = insertSlots(ctx, pool, slots); err != nil {
				return fmt.Errorf("insert slots for room %s day %s: %w",
					s.roomID, day.Format(time.DateOnly), err)
			}
			totalSlots += len(slots)
		}
	}

	log.Printf("seeded %d slots total", totalSlots)

	return nil
}

type slot struct {
	roomID    string
	startTime time.Time
	endTime   time.Time
}

func buildDaySlots(roomID string, day, schedStart, schedEnd time.Time) []slot {
	dayStart := time.Date(
		day.Year(), day.Month(), day.Day(),
		schedStart.Hour(), schedStart.Minute(), 0, 0,
		time.UTC,
	)
	dayEnd := time.Date(
		day.Year(), day.Month(), day.Day(),
		schedEnd.Hour(), schedEnd.Minute(), 0, 0,
		time.UTC,
	)

	var slots []slot
	for cur := dayStart; !cur.Add(slotDuration).After(dayEnd); cur = cur.Add(slotDuration) {
		slots = append(slots, slot{
			roomID:    roomID,
			startTime: cur,
			endTime:   cur.Add(slotDuration),
		})
	}

	return slots
}

func insertSlots(ctx context.Context, pool *pgxpool.Pool, slots []slot) error {
	if len(slots) == 0 {
		return nil
	}

	for _, s := range slots {
		_, err := pool.Exec(ctx, `
			INSERT INTO slots (id, room_id, start_time, end_time, is_available)
			VALUES ($1, $2, $3, $4, true)
			ON CONFLICT (room_id, start_time) DO NOTHING
		`, uuid.New().String(), s.roomID, s.startTime, s.endTime)
		if err != nil {
			return fmt.Errorf("insert slot: %w", err)
		}
	}

	return nil
}
