package db

import (
	//"database/sql"
	"fmt"
	//"github.com/karpovgv-gif/go_final_project/pkg/db"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (string, error) {
	var id int64

	stats := db.Stats()

	fmt.Printf("DEBUG: OpenConnections=%d, InUse=%d, Idle=%d\n", stats.OpenConnections, stats.InUse, stats.Idle)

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

func Tasks(limit int) ([]*Task, error) {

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
