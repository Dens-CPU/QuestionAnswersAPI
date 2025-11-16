# Этап сборки
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Копирование зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копирование всего приложения
COPY . .

# Сборка бинарного файла
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd

# Финальный образ
FROM alpine:latest

WORKDIR /root/

# Копирование бинарного файла 
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]