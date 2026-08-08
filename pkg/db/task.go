package db

import (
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

func AddTask(task *Task) (string, error) {
	var id int64

	stats := db.Stats()
	fmt.Printf("DEBUG: OpenConnections=%d, InUse=%d, Idle=%d\n", stats.OpenConnections, stats.InUse, stats.Idle)

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	result, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return "", fmt.Errorf("ошибка вставки задачи: %w", err)
	}

	if err != nil {
		// 👇 Еще один лог ошибки, чтобы видеть точный текст
		fmt.Printf("DEBUG ERROR: %v\n", err)
		return "", fmt.Errorf("ошибка вставки задачи: %w", err)
	}

	id, err = result.LastInsertId()
	if err != nil {
		return "", fmt.Errorf("AddTask: ошибка получения ID: %w", err)
	}

	idStr := strconv.FormatInt(id, 10)

	return idStr, nil
}
