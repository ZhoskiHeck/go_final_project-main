package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"go_final_project-main/pkg/api"
	"go_final_project-main/pkg/db"
)

// Start - запускает HTTP сервер
func Start() error {
	// Определяем порт из переменной окружения или используем значение по умолчанию
	port := getPort()

	// Получаем путь к файлу БД через функцию из пакета db
	dbFile := db.GetDBFile()

	// Инициализируем БД
	if err := db.Init(dbFile); err != nil {
		return fmt.Errorf("DB init error: %w", err)
	}
	defer db.Close()

	// Настраиваем обработчики
	setupRoutes()

	// Запускаем сервер
	fmt.Printf("Server running on port %s\n", port)
	fmt.Printf("DB file: %s\n", dbFile)
	fmt.Printf("Ctrl+C to stop the server")

	return http.ListenAndServe(":"+port, nil)
}

// getPort - возвращает порт из переменной окружения TODO_PORT или значение по умолчанию
func getPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	return port
}

// setupRoutes - настраивает все маршруты
func setupRoutes() {
	// Сначала настраиваем API маршруты
	api.Init()

	// Затем настраиваем файловый сервер для всех остальных маршрутов
	setupFileServer()
}

// setupFileServer - настраивает файловый сервер для статических файлов
func setupFileServer() {
	// Получаем путь к текущей директории
	currentDir, err := os.Getwd()
	if err != nil {
		log.Printf("Error getting current directory: %v", err)
	}

	// Формируем путь к директории web
	webDir := filepath.Join(currentDir, "web")
	log.Printf("Files directory: %s", webDir)

	// Создаем файловый сервер для директории web
	fs := http.FileServer(http.Dir(webDir))

	// Обрабатываем все запросы, кроме /api/
	http.Handle("/", fs)

	log.Println("File server configured")
}
