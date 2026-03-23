COMPOSE_PROJECT=docker-compose.yaml
COMPOSE_DIR= .
ROOM_ID=8a34952f-6e0e-476e-a760-080a2d29bd2 // Example Room ID for load testing, replace with actual ID as needed
TEST_DATE=2024-06-01 // YYYY-MM-DD
up:
	cd $(COMPOSE_DIR) && docker-compose -f docker-compose.yaml up -d --build

restart: down up

LOCAL_BIN:=$(CURDIR)/bin

install-deps:
	GOBIN=$(LOCAL_BIN) go install github.com/golang-migrate/migrate
	GOBIN=$(LOCAL_BIN) go install github.com/golang/mock/mockgen@v1.6.0

get-deps:
	go get -u github.com/golang-migrate/migrate

install-golangci-lint:
	GOBIN=$(LOCAL_BIN) go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

lint:
	golangci-lint run ./...

lint-fix: install-golangci-lint
	$(LOCAL_BIN)/golangci-lint run ./... --config .golangci.yml --fix

format:
	gofmt -w -s ./internal ./cmd ./tests


.PHONY: seed
seed:
	go run ./cmd/seed/main.go

.PHONY: load-test

load-test:
	k6 run \
		--env BASE_URL=http://localhost:8080 \
		--env ROOM_ID=$(ROOM_ID) \
		--env TEST_DATE=$(TEST_DATE) \
		load_test.js

.PHONY: mock
mock:
	mockery

.PHONY: cover
cover:
	go test -short -count=1 -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
	rm coverage.out

.PHONY: swagger
swagger:
	swag init -g cmd/api/main.go -o docs