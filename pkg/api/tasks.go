package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/karpovgv-gif/go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50) // в параметре максимальное количество записей
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}

// Обработчик GET /api/task?id=<id>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, task)
}

// Обработчик PUT /api/task
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Неверный формат JSON"})
		return
	}
	defer r.Body.Close()

	fmt.Printf("DEBUG updateTaskHandler: decoded task.ID=%s, Title=%s\n", task.ID, task.Title)

	// Проверка: id должен быть указан
	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"})
		return
	}

	// Проверка заголовка (как в addTaskHandler)
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Пустой заголовок задачи"})
		return
	}

	// Проверка даты (можно вынести в отдельную функцию или использовать checkDate)
	if task.Date != "" {
		if err := checkDate(&task); err != nil {
			writeJson(w, map[string]string{"error": "Передана некорректная дата"})
			return
		}
	}

	if task.Repeat != "" {
		if err := checkRepeat(task.Repeat); err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	}

	// Обновляем задачу
	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// Успех — возвращаем пустой JSON
	writeJson(w, map[string]string{})
}
