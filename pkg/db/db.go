package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Глобальная переменная для хранения подключения к БД
var DB *sql.DB

// Схема для создания таблицы и индекса
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Init - инициализирует базу данных
func Init(dbFile string) error {
	// Проверяем, что путь к файлу БД не пустой
	if dbFile == "" {
		return fmt.Errorf("db file path not specified")
	}

	// Проверяем существование директории для файла БД
	dbDir := filepath.Dir(dbFile)
	if dbDir != "." && dbDir != "" {
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return fmt.Errorf("failed to create db directory: %w", err)
		}
	}

	// Проверяем существование файла БД
	_, err := os.Stat(dbFile)
	needCreate := os.IsNotExist(err)

	// Открываем БД
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("failed to open db: %w", err)
	}

	// Проверяем соединение
	if err = db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to connect to db: %w", err)
	}

	// Если файл не существовал, создаем таблицу и индекс
	if needCreate {
		log.Printf("Db file '%s' not found, creating a new database", dbFile)
		_, err = db.Exec(schema)
		if err != nil {
			db.Close()
			return fmt.Errorf("failed to create tables: %w", err)
		}
		log.Println("Table 'scheduler' created successfully")
	} else {
		log.Printf("Connecting to existing db: %s", dbFile)
	}

	// Сохраняем подключение в глобальной переменной
	DB = db
	return nil
}

// Close - закрывает соединение с БД
func Close() error {
	if DB != nil {
		err := DB.Close()
		DB = nil
		return err
	}
	return nil
}

// GetDBFile - возвращает путь к файлу БД с приоритетом:
// 1. Переменная окружения TODO_DBFILE
// 2. Значение по умолчанию "scheduler.db"
func GetDBFile() string {
	// Проверяем переменную окружения
	if envPath := os.Getenv("TODO_DBFILE"); envPath != "" {
		log.Printf("Using db path from environment variable: %s", envPath)
		return envPath
	}

	// Используем значение по умолчанию
	defaultPath := "scheduler.db"
	log.Printf("Using default db path: %s", defaultPath)
	return defaultPath
}
