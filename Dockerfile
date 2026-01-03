# Simple Dockerfile for order-service
FROM golang:1.24.0 AS builder

WORKDIR /app

# Устанавливаем системные зависимости ДЛЯ DEBIAN (apt вместо apk)
RUN apt-get update && apt-get install -y git ca-certificates tzdata && \
    rm -rf /var/lib/apt/lists/*

# Копируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o order-service ./main.go

# Минимальный runtime образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata curl

# Создаем пользователя для безопасности
RUN addgroup -g 1001 -S appuser && \
    adduser -u 1001 -S appuser -G appuser

WORKDIR /app

# Копируем бинарник из builder stage
COPY --from=builder /app/order-service .

USER appuser

# Открываем порт (изменен на 8075 как в вашем коде)
EXPOSE 8075

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -f http://localhost:8075/order/health || exit 1

# Запуск приложения
CMD ["./order-service"]