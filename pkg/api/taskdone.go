package api

import (
	"net/http"
	"time"

	"go_final_project-main/pkg/db"
)

// TaskDoneHandler - обрабатывает POST запросы для отметки задачи выполненной
func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodPost {
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
		return
	}

	// Получаем ID из параметров запроса
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Task ID not specified", http.StatusBadRequest)
		return
	}

	// Получаем задачу из базы данных
	task, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusNotFound)
		return
	}

	// Если правило повторения пустое - удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// Есть правило повторения - вычисляем следующую дату
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Обновляем дату задачи
		err = db.UpdateTaskDate(id, nextDate)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Возвращаем успешный ответ
	writeJSONResponse(w, map[string]interface{}{}, http.StatusOK)
}
