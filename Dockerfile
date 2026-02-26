FROM golang:1.25

# Создаем рабочую директорию
WORKDIR /app

# Копируем файлы зависимостей сначала (для кэширования)
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Объявляем порт
EXPOSE 7540

# Запускаем приложение
CMD ["go", "run", "main.go"]