package api

import (
	"net/http"

	"go_final_project-main/pkg/db"
)

// TasksResp - структура ответа со списком задач
type TasksResp struct {
	Tasks []db.Task `json:"tasks"`
}

// TasksHandler - обрабатывает GET запросы для получения списка задач
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodGet {
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
		return
	}

	// Получаем параметр поиска (если есть)
	search := r.URL.Query().Get("search")

	// Получаем задачи из базы данных (ограничиваем 50 записями)
	tasks, err := db.GetTasks(50, search)
	if err != nil {
		writeJSONError(w, "Error getting task list", http.StatusInternalServerError)
		return
	}

	// Отправляем ответ
	response := TasksResp{
		Tasks: tasks,
	}
	writeJSONResponse(w, response, http.StatusOK)
}
