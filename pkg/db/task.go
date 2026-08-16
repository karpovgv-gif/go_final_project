package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Добавляем задачу
func AddTask(task *Task) (string, error) {
	if db == nil {
		return "", fmt.Errorf("база данных не инициализирована (db == nil)")
	}
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return "", fmt.Errorf("ошибка вставки задачи: %w", err)
	}

	id, err = result.LastInsertId()
	if err != nil {
		return "", fmt.Errorf("AddTask: ошибка получения ID: %w", err)
	}

	idStr := strconv.FormatInt(id, 10)

	return idStr, nil
}

// Получаем список задач
func Tasks(limit int) ([]*Task, error) {

	if db == nil {
		return nil, fmt.Errorf("база данных не инициализирована (db == nil)")
	}

	query := ("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?")

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос в bd: %w", err)
	}
	defer rows.Close()

	result := make([]*Task, 0)

	for rows.Next() {
		task := &Task{}

		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать из bd: %w", err)
		}

		result = append(result, task)

	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации строк: %w", err)
	}

	return result, nil
}

// Получаем задачу по номеру id
func GetTask(id string) (*Task, error) {
	if db == nil {
		return nil, fmt.Errorf("база данных не инициализирована (db == nil)")
	}

	task := &Task{}
	query := "SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?"

	err := db.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("задача не найдена")
		}
		return nil, fmt.Errorf("не удалось выполнить запрос в БД: %w", err)
	}

	return task, nil
}

// Обновляем задачу
func UpdateTask(task *Task) error {
	if db == nil {
		return fmt.Errorf("база данных не инициализирована (db == nil)")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("ошибка обновления задачи: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения RowsAffected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// Обновляем дату у задачи по номеру id
func UpdateDate(next string, id string) error {
	if db == nil {
		return fmt.Errorf("база данных не инициализирована (db == nil)")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := db.Exec(query, next, id)
	if err != nil {
		return fmt.Errorf("ошибка обновления задачи: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения RowsAffected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// Удаляем задачу
func DeleteTask(id string) error {
	if db == nil {
		return fmt.Errorf("база данных не инициализирована (db == nil)")
	}

	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("ошибка удаления задачи: %w", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка получения RowsAffected: %w", err)
	}

	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}
