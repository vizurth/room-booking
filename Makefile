COMPOSE_FILE  := docker-compose.yaml
COMPOSE_DIR   := .

ROOM_ID   ?= 8a34952f-6e0e-476e-a760-080a2d29bd2 // ID комнаты для нагрузочного теста
TEST_DATE ?= 2024-06-01 // Дата для генерации тестовых данных в нагрузочном тесте (формат YYYY-MM-DD)


.PHONY: help up down seed swagger mock test cover load-test install-golangci-lint lint lint-fix
help:
	@echo ""
	@echo "  make up           — поднять сервис в Docker"
	@echo "  make seed         — заполнить БД тестовыми данными"
	@echo "  make swagger      — сгенерировать Swagger документацию"
	@echo "  make mock         — сгенерировать моки через mockery"
	@echo "  make lint         — запустить линтер"
	@echo "  make lint-fix     — запустить линтер с автоисправлением"
	@echo "  make cover        — запустить тесты и открыть отчёт о покрытии"
	@echo "  make load-test    — запустить нагрузочный тест (k6)"
	@echo "  make e2e-test      — запустить end-to-end тесты"
	@echo ""

up:
	cd $(COMPOSE_DIR) && docker-compose -f $(COMPOSE_FILE) up -d --build

down:
	cd $(COMPOSE_DIR) && docker-compose -f $(COMPOSE_FILE) down

seed:
	go run ./cmd/seed/main.go

swagger:
	swag init -g cmd/api/main.go -o docs

mock:
	mockery

test:
	go test -short -count=1 ./...

cover:
	go test -short -count=1 -race -coverprofile=coverage.out \
		./internal/domain/... \
		./internal/usecase/... \
		./internal/server/handler/... \
		./internal/jwt/... \
		./internal/hash/...
	go tool cover -html=coverage.out
	rm coverage.out

e2e-test:
	go test ./test/e2e/... -v -timeout 120s

load-test:
	k6 run \
		--env BASE_URL=http://localhost:8080 \
		--env ROOM_ID=$(ROOM_ID) \
		--env TEST_DATE=$(TEST_DATE) \
		load_test.js

install-golangci-lint:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run ./... --config .golangci.yml --fix