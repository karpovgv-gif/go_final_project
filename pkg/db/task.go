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

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return "", fmt.Errorf("AddTask: Ошибка добавления значений в таблицу %w", err)
	}

	id, err = res.LastInsertId()
	if err != nil {
		return "", fmt.Errorf("AddTask: ошибка получения ID: %w", err)
	}

	idStr := strconv.FormatInt(id, 10)

	return idStr, nil
}
