package api

import (
	"encoding/json"
	"net/http"

	"go_final_project-main/pkg/db"
)

// GetTaskHandler - обрабатывает GET запросы для получения задачи
func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	// Отправляем ответ
	writeJSONResponse(w, task, http.StatusOK)
}

// UpdateTaskHandler - обрабатывает PUT запросы для обновления задачи
func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Декодируем JSON из тела запроса
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "JSON deserialization error", http.StatusBadRequest)
		return
	}

	// Проверяем, что указан ID
	if task.ID == "" {
		writeJSONError(w, "Task ID not specified", http.StatusBadRequest)
		return
	}

	// Проверяем обязательное поле title
	if task.Title == "" {
		writeJSONError(w, "Task title not specified", http.StatusBadRequest)
		return
	}

	// Проверяем и корректируем дату
	if err := checkAndFixDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Обновляем задачу в базе данных
	err := db.UpdateTask(&task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ
	writeJSONResponse(w, map[string]interface{}{}, http.StatusOK)
}

// DeleteTaskHandler - обрабатывает DELETE запросы для удаления задачи
func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из параметров запроса
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Task ID not specified", http.StatusBadRequest)
		return
	}

	// Удаляем задачу из базы данных
	err := db.DeleteTask(id)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ
	writeJSONResponse(w, map[string]interface{}{}, http.StatusOK)
}
