# syntax=docker/dockerfile:1.4
FROM golang:1.25-alpine AS builder
LABEL authors="vizuth"

WORKDIR /build

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./

# Скачиваем зависимости с кэшированием
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Устанавливаем swag для генерации swagger документации
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Копируем исходный код
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY config/ ./config/
COPY migrations/ ./migrations/

# Генерируем swagger документацию
RUN swag init -g cmd/api/main.go -o docs

# Собираем приложение с кэшированием сборки
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux go build -o avito-service ./cmd/api/main.go

# Финальный образ
FROM gcr.io/distroless/base-debian12 AS runner

WORKDIR /app

# Копируем конфигурацию, миграции и бинарник
COPY --from=builder /build/config/ ./config/
COPY --from=builder /build/migrations/ ./migrations/
COPY --from=builder /build/avito-service .

CMD ["./avito-service"]