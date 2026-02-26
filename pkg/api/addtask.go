package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go_final_project-main/pkg/db"
)

// AddTaskHandler - обрабатывает POST запросы для добавления задачи
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodPost {
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
		return
	}

	// Декодируем JSON из тела запроса
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, "Error deserializing JSON", http.StatusBadRequest)
		return
	}

	// Проверяем обязательное поле title
	if task.Title == "" {
		writeJSONError(w, "Task title is required", http.StatusBadRequest)
		return
	}

	// Проверяем и корректируем дату
	if err := checkAndFixDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Добавляем задачу в базу данных
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, "Error adding task", http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ с ID задачи
	response := map[string]interface{}{
		"id": id,
	}
	writeJSONResponse(w, response, http.StatusOK)
}

// checkAndFixDate - проверяет и корректирует дату задачи
func checkAndFixDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(DateFormat)

	// Если дата не указана, используем сегодняшнюю
	if task.Date == "" {
		task.Date = today
		return nil
	}

	// Проверяем, что дата в правильном формате
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format")
	}

	// Проверяем правило повторения, если оно указано
	if task.Repeat != "" {
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	// Если дата равна today, оставляем как есть (для теста)
	if task.Date == today {
		return nil
	}

	// Если дата задачи меньше сегодняшней
	if t.Before(now) {
		if task.Repeat == "" {
			// Без правила повторения - ставим сегодняшнюю дату
			task.Date = today
		} else {
			// С правилом повторения - используем следующую дату
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = nextDate
		}
	}
	// Если дата задачи больше сегодняшней - оставляем как есть

	return nil
}

// writeJSONError - отправляет ошибку в формате JSON
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]string{
		"error": message,
	}
	writeJSONResponse(w, response, statusCode)
}

// writeJSONResponse отправляет ответ в формате JSON
func writeJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Error forming response", http.StatusInternalServerError)
	}
}
