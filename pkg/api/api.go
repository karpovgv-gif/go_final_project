package api

import "net/http"

func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("POST /api/addtask", addTaskHandler)
	http.HandleFunc("GET /api/tasks", tasksHandler)
}
