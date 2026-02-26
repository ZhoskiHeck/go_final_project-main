package api

import (
	"log"
	"net/http"
)

// Константа для формата даты
const DateFormat = "20060102"

// Init - регистрирует все обработчики API
func Init() {
	// Регистрируем обработчик для /api/nextdate (без аутентификации)
	http.HandleFunc("/api/nextdate", NextDateHandler)

	// Регистрируем обработчик для /api/signin (без аутентификации)
	http.HandleFunc("/api/signin", SigninHandler)

	// Регистрируем обработчики, требующие аутентификации
	http.HandleFunc("/api/task", AuthMiddleware(TaskHandler))
	http.HandleFunc("/api/tasks", AuthMiddleware(TasksHandler))
	http.HandleFunc("/api/task/done", AuthMiddleware(TaskDoneHandler))

	log.Println("API handlers registered")
}

// TaskHandler - обрабатывает все запросы к /api/task в зависимости от метода
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		GetTaskHandler(w, r)
	case http.MethodPut:
		UpdateTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	default:
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
	}
}
