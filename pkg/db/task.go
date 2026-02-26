package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

// Task - представляет задачу в планировщике
type Task struct {
	ID      string `json:"id"`      // идентификатор задачи
	Date    string `json:"date"`    // дата задачи в формате 20060102
	Title   string `json:"title"`   // заголовок задачи (обязательное поле)
	Comment string `json:"comment"` // комментарий к задаче
	Repeat  string `json:"repeat"`  // правило повторения
}

// AddTask - добавляет новую задачу в базу данных
func AddTask(task *Task) (int64, error) {
	// SQL запрос для вставки новой задачи
	query := `INSERT INTO scheduler (date, title, comment, repeat) 
	          VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	// Получаем ID добавленной записи
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// GetTask - возвращает задачу по идентификатору
func GetTask(id string) (*Task, error) {
	// Преобразуем строковый ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid task ID")
	}

	// SQL запрос для получения задачи по ID
	query := `SELECT id, date, title, comment, repeat 
	          FROM scheduler WHERE id = ?`

	var task Task
	var dbID int64
	err = DB.QueryRow(query, taskID).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}

	task.ID = strconv.FormatInt(dbID, 10)
	return &task, nil
}

// UpdateTask - обновляет существующую задачу
func UpdateTask(task *Task) error {
	// Преобразуем строковый ID в число
	taskID, err := strconv.Atoi(task.ID)
	if err != nil {
		return fmt.Errorf("invalid task ID")
	}

	// SQL запрос для обновления задачи
	query := `UPDATE scheduler 
	          SET date = ?, title = ?, comment = ?, repeat = ? 
	          WHERE id = ?`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, taskID)
	if err != nil {
		return err
	}

	// Проверяем, была ли обновлена запись
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// UpdateTaskDate - обновляет только дату задачи
func UpdateTaskDate(id string, newDate string) error {
	// Преобразуем строковый ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid task ID")
	}

	// SQL запрос для обновления даты задачи
	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	res, err := DB.Exec(query, newDate, taskID)
	if err != nil {
		return err
	}

	// Проверяем, была ли обновлена запись
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// DeleteTask - удаляет задачу по идентификатору
func DeleteTask(id string) error {
	// Преобразуем строковый ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid task ID")
	}

	// SQL запрос для удаления задачи
	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := DB.Exec(query, taskID)
	if err != nil {
		return err
	}

	// Проверяем, была ли удалена запись
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// GetTasks - возвращает список задач с возможностью поиска
func GetTasks(limit int, search string) ([]Task, error) {
	var rows *sql.Rows
	var err error

	query := `SELECT id, date, title, comment, repeat 
	          FROM scheduler`

	// Если есть поисковый запрос
	if search != "" {
		// Проверяем, является ли поиск датой в формате DD.MM.YYYY
		if len(search) == 10 && search[2] == '.' && search[5] == '.' {
			// Преобразуем дату из формата DD.MM.YYYY в YYYYMMDD
			date := search[6:10] + search[3:5] + search[0:2]
			query += ` WHERE date = ? ORDER BY date LIMIT ?`
			rows, err = DB.Query(query, date, limit)
		} else {
			// Поиск по подстроке в title или comment
			searchPattern := "%" + search + "%"
			query += ` WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`
			rows, err = DB.Query(query, searchPattern, searchPattern, limit)
		}
	} else {
		// Без поиска - просто все задачи
		query += ` ORDER BY date LIMIT ?`
		rows, err = DB.Query(query, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		var id int64
		err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// Если задач нет, возвращаем пустой слайс, а не nil
	if tasks == nil {
		tasks = make([]Task, 0)
	}

	return tasks, nil
}
