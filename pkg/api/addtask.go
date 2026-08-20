package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/karpovgv-gif/go_final_project/pkg/db"
)

func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		fmt.Printf("Ошибка чтения JSON: %v", err)
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var t time.Time

	err := json.NewDecoder(r.Body).Decode(&task)

	if err != nil {
		writeJson(w, map[string]string{"error": "Неверный формат JSON"})
		return
	}

	defer r.Body.Close()

	if strings.TrimSpace(task.Title) == "" {
		writeJson(w, map[string]string{"error": "Пустой заголовок задачи"})
		return
	}

	now := time.Now()

	if task.Date == "" {
		t = time.Now()
		task.Date = t.Format("20060102")
	} else {
		if err = checkDate(&task); err != nil {
			writeJson(w, map[string]string{"error": "Передана некорректная дата"})
			return
		}
		t, err = time.Parse("20060102", task.Date)
		if err != nil {
			writeJson(w, map[string]string{"error": "Некорректная дата"})
			return
		}

	}

	if task.Repeat == "" {
		if afterNow(now, t) {
			task.Date = now.Format("20060102")
		}
	}

	if task.Repeat != "" {
		if afterNow(now, t) {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJson(w, map[string]string{"error": "Ошибка в вычислении NextDate"})
				return
			}
			task.Date = next
		}
	}
	newID, err := db.AddTask(&task)

	if err != nil {
		writeJson(w, map[string]string{"error": "Не удалось сохранить задачу: " + err.Error()})
		return
	}
	writeJson(w, map[string]string{"id": newID})
}

func checkDate(task *db.Task) error {
	if task.Date == "" {
		return nil
	}

	_, err := time.Parse("20060102", task.Date)
	if err != nil {
		return fmt.Errorf("некорректный формат даты: %w", err)
	}
	return nil
}
