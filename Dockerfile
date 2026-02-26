# Этап 1: Сборка приложения
FROM golang:1.25-alpine AS builder

# Устанавливаем необходимые зависимости
RUN apk add --no-cache git

# Создаем рабочую директорию
WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение для Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o todo-scheduler ./main.go

# Этап 2: Финальный образ
FROM alpine:latest

# Устанавливаем необходимые пакеты
RUN apk add --no-cache ca-certificates tzdata

# Создаем непривилегированного пользователя
RUN adduser -D -u 1000 appuser

# Создаем рабочую директорию
WORKDIR /app

# Копируем скомпилированное приложение из этапа сборки
COPY --from=builder /app/todo-scheduler .

# Копируем директорию web
COPY --from=builder /app/web ./web

# Создаем директорию для данных
RUN mkdir -p /data && chown appuser:appuser /data

# Переключаемся на непривилегированного пользователя
USER appuser

# Объявляем порт
EXPOSE 7540

# Устанавливаем переменные окружения по умолчанию
ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

# Запускаем приложение
CMD ["./todo-scheduler"]