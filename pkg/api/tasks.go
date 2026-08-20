package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/karpovgv-gif/go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// Обработчик GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {

	const taskLimit = 50

	tasks, err := db.Tasks(taskLimit) // в параметре максимальное количество записей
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

	// Проверка: id должен быть указан
	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"})
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Пустой заголовок задачи"})
		return
	}

	// Проверка даты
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

	writeJson(w, map[string]string{})
}

// Обработчик POST /api/task/done
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	} else {
		nextDate := task.Date
		now := time.Now()
		repeat := task.Repeat

		doneDate, err := NextDate(now, nextDate, repeat)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
		err = db.UpdateDate(doneDate, id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJson(w, map[string]string{})
}

// Обработчик DELETE /api/task
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]string{})

}
