//nolint:noctx
package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/vizurth/test-backend-1-vizurth/internal/conference"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/hash"
	myjwt "github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository"
	"github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/handler"
	"github.com/vizurth/test-backend-1-vizurth/internal/usecase"
)

// testServer держит httptest.Server и токены для тестов.
type testServer struct {
	server     *httptest.Server
	adminToken string
	userToken  string
}

// setupTestServer поднимает PostgreSQL в Docker, применяет миграции
// и запускает реальный HTTP сервер через httptest.
func setupTestServer(t *testing.T) *testServer {
	t.Helper()
	ctx := context.Background()

	// Поднимаем PostgreSQL в Docker
	container, err := tcpostgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:16-alpine"),
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Парсим host и port из connStr для PostgresConfig
	pgCfg := repository.PostgresConfig{
		Host:            "localhost",
		SSLMode:         "disable",
		MigrationsPath:  "../../migrations",
		MaxOpenConns:    10,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
		Timeout:         10 * time.Second,
	}

	// Достаём host/port/user/pass/db из connStr
	var host, port, user, pass, dbname string
	_, err = fmt.Sscanf(connStr,
		"postgres://%s:%s@%s/%s?",
		&user, &pass, &host, &dbname)
	if err != nil {
		// Парсим напрямую через url
		pgCfg.Host = "localhost"
		pgCfg.Username = "test"
		pgCfg.Password = "test"
		pgCfg.Database = "testdb"
		// Получаем порт из контейнера
		mappedPort, portErr := container.MappedPort(ctx, "5432")
		require.NoError(t, portErr)
		pgCfg.Port = mappedPort.Port()
	} else {
		_ = port
		pgCfg.Host = host
		pgCfg.Username = user
		pgCfg.Password = pass
		pgCfg.Database = dbname
	}

	log, err := logger.New()
	require.NoError(t, err)
	repoCtx := logger.With(ctx, log)

	repos, trManager, err := repository.NewRepositoryWithTxManager(repoCtx, pgCfg)
	require.NoError(t, err)

	t.Cleanup(func() {
		repos.Close()
	})

	// Собираем зависимости как в app.go
	tokenManager := myjwt.NewTokenManager("test-secret", 24*time.Hour)
	hasher := hash.NewBcryptHasher()
	conferenceService := conference.NewMockConferenceService(0, time.Millisecond)

	userUC := usecase.NewUserUseCase(repos.User, tokenManager, hasher)
	roomUC := usecase.NewRoomUseCase(repos.Room)
	scheduleUC := usecase.NewScheduleUseCase(repos.Schedule)
	slotUC := usecase.NewSlotUseCase(repos.Slot, repos.Schedule)
	bookingUC := usecase.NewBookingUseCase(repos.Booking, repos.Slot, trManager, conferenceService)

	userHandler := handler.NewUserHandler(userUC)
	roomHandler := handler.NewRoomHandler(roomUC, tokenManager)
	scheduleHandler := handler.NewScheduleHandler(scheduleUC, slotUC, tokenManager)
	slotHandler := handler.NewSlotHandler(slotUC, tokenManager)
	bookingHandler := handler.NewBookingHandler(bookingUC, tokenManager)

	srv := server.New(repoCtx, log, config.HTTPConfig{
		Host: "localhost",
		Port: "0",
	}, userHandler, roomHandler, scheduleHandler, slotHandler, bookingHandler)

	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
	})

	// Получаем токены через dummyLogin
	adminToken := dummyLogin(t, ts.URL, "admin")
	userToken := dummyLogin(t, ts.URL, "user")

	return &testServer{
		server:     ts,
		adminToken: adminToken,
		userToken:  userToken,
	}
}

func dummyLogin(t *testing.T, baseURL, role string) string {
	t.Helper()

	body, _ := json.Marshal(map[string]string{"role": role})
	resp, err := http.Post(baseURL+"/dummyLogin", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.NotEmpty(t, result["token"])

	return result["token"]
}

func doE2ERequest(t *testing.T, ts *testServer, method, path, token string, body any) *http.Response {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}

	req, err := http.NewRequest(method, ts.server.URL+path, &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	return resp
}

// ─── E2E: создание переговорки → расписание → бронь ──────────────────────────

func TestE2E_CreateRoomScheduleBooking(t *testing.T) {
	t.Parallel()
	ts := setupTestServer(t)

	// Шаг 1: admin создаёт переговорку
	resp := doE2ERequest(t, ts, http.MethodPost, "/rooms/create", ts.adminToken, map[string]any{
		"name":        "E2E Room",
		"description": "Test room",
		"capacity":    10,
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var roomResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&roomResp))
	room := roomResp["room"].(map[string]any)
	roomID := room["id"].(string)
	assert.NotEmpty(t, roomID)
	t.Logf("Created room: %s", roomID)

	// Шаг 2: admin создаёт расписание для переговорки
	// Все дни недели 1-7, 09:00-18:00
	resp = doE2ERequest(t, ts, http.MethodPost,
		fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		ts.adminToken,
		map[string]any{
			"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
			"startTime":  "09:00",
			"endTime":    "18:00",
		},
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var schedResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&schedResp))
	schedule := schedResp["schedule"].(map[string]any)
	assert.Equal(t, roomID, schedule["roomId"])
	t.Logf("Created schedule for room: %s", roomID)

	// Шаг 3: user получает список слотов
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)
	resp = doE2ERequest(t, ts,
		http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var slotsResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&slotsResp))
	slots := slotsResp["slots"].([]any)
	require.NotEmpty(t, slots, "должны быть доступные слоты после создания расписания")

	slotID := slots[0].(map[string]any)["id"].(string)
	t.Logf("Found %d slots, using slot: %s", len(slots), slotID)

	// Шаг 4: user бронирует слот
	resp = doE2ERequest(t, ts, http.MethodPost, "/bookings/create", ts.userToken, map[string]any{
		"slotId": slotID,
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var bookingResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&bookingResp))
	booking := bookingResp["booking"].(map[string]any)
	bookingID := booking["id"].(string)

	assert.NotEmpty(t, bookingID)
	assert.Equal(t, slotID, booking["slotId"])
	assert.Equal(t, "active", booking["status"])
	t.Logf("Created booking: %s", bookingID)

	// Шаг 5: проверяем что слот больше недоступен
	resp = doE2ERequest(t, ts,
		http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	require.NoError(t, json.NewDecoder(resp.Body).Decode(&slotsResp))
	slotsAfter := slotsResp["slots"].([]any)
	assert.Equal(t, len(slots)-1, len(slotsAfter), "после бронирования слотов должно стать меньше на 1")
}

// ─── E2E: отмена брони ────────────────────────────────────────────────────────

func TestE2E_CancelBooking(t *testing.T) {
	t.Parallel()
	ts := setupTestServer(t)

	// Создаём комнату
	resp := doE2ERequest(t, ts, http.MethodPost, "/rooms/create", ts.adminToken, map[string]any{
		"name":     "Cancel Test Room",
		"capacity": 5,
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var roomResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&roomResp))
	roomID := roomResp["room"].(map[string]any)["id"].(string)

	// Создаём расписание
	resp = doE2ERequest(t, ts, http.MethodPost,
		fmt.Sprintf("/rooms/%s/schedule/create", roomID),
		ts.adminToken,
		map[string]any{
			"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
			"startTime":  "09:00",
			"endTime":    "18:00",
		},
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	// Получаем слоты
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)
	resp = doE2ERequest(t, ts,
		http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var slotsResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&slotsResp))
	slots := slotsResp["slots"].([]any)
	require.NotEmpty(t, slots)
	slotID := slots[0].(map[string]any)["id"].(string)

	// Бронируем слот
	resp = doE2ERequest(t, ts, http.MethodPost, "/bookings/create", ts.userToken, map[string]any{
		"slotId": slotID,
	})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var bookingResp map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&bookingResp))
	bookingID := bookingResp["booking"].(map[string]any)["id"].(string)

	// Отменяем бронь
	resp = doE2ERequest(t, ts,
		http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	t.Logf("Cancelled booking: %s", bookingID)

	// Идемпотентность: повторная отмена тоже должна вернуть 200
	resp = doE2ERequest(t, ts,
		http.MethodPost,
		fmt.Sprintf("/bookings/%s/cancel", bookingID),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	t.Log("Idempotent cancel: OK")

	// Слот снова доступен
	resp = doE2ERequest(t, ts,
		http.MethodGet,
		fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow),
		ts.userToken,
		nil,
	)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	require.NoError(t, json.NewDecoder(resp.Body).Decode(&slotsResp))
	slotsAfterCancel := slotsResp["slots"].([]any)
	assert.Equal(t, len(slots), len(slotsAfterCancel), "после отмены слот должен снова быть доступен")
}
