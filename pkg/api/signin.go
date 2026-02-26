package api

import (
	"encoding/json"
	"net/http"
	"os"
)

// SigninRequest - структура запроса на аутентификацию
type SigninRequest struct {
	Password string `json:"password"`
}

// SigninResponse - структура успешного ответа
type SigninResponse struct {
	Token string `json:"token"`
}

// SigninHandler - обрабатывает POST запросы для аутентификации
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodPost {
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
		return
	}

	// Декодируем JSON из тела запроса
	var req SigninRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Получаем пароль из переменной окружения
	expectedPassword := os.Getenv("TODO_PASSWORD")
	if expectedPassword == "" {
		// Если пароль не задан, аутентификация не требуется
		writeJSONError(w, "Authentication is not configured", http.StatusInternalServerError)
		return
	}

	// Проверяем пароль
	if req.Password != expectedPassword {
		writeJSONError(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	// Генерируем JWT токен
	token, err := GenerateToken(req.Password)
	if err != nil {
		writeJSONError(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Отправляем успешный ответ с токеном
	response := SigninResponse{
		Token: token,
	}
	writeJSONResponse(w, response, http.StatusOK)
}
