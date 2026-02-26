package api

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims - структура для JWT claims
type Claims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

// secretKey - для подписи JWT (можно сделать из переменной окружения)
var secretKey = []byte("your-secret-key-change-in-production")

// GenerateToken - создает JWT токен на основе пароля
func GenerateToken(password string) (string, error) {
	// Создаем claims
	claims := Claims{
		PasswordHash: hashPassword(password),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Создаем токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен
	return token.SignedString(secretKey)
}

// ValidateToken - проверяет валидность токена
func ValidateToken(tokenString string) (bool, error) {
	// Получаем пароль из переменной окружения
	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		// Если пароль не задан, аутентификация не требуется
		return true, nil
	}

	// Парсим токен
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return false, err
	}

	// Проверяем валидность и сверяем хэш пароля
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.PasswordHash == hashPassword(password), nil
	}

	return false, nil
}

// hashPassword - создает простой хэш пароля (не для production!)
func hashPassword(password string) string {
	// Простое хэширование для демонстрации
	// В реальном проекте используйте bcrypt или аналоги
	return fmt.Sprintf("%x", password)
}

// AuthMiddleware - middleware для проверки аутентификации
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, требуется ли аутентификация
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			// Если пароль не задан, пропускаем все запросы
			next(w, r)
			return
		}

		// Получаем токен из куки
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Валидируем токен
		valid, err := ValidateToken(cookie.Value)
		if err != nil || !valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Токен валиден, пропускаем запрос
		next(w, r)
	})
}
