package main

import (
	"log"
	"net/http"
	"os"

	"github.com/karpovgv-gif/go_final_project/pkg/api"
	"github.com/karpovgv-gif/go_final_project/pkg/db"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal("Не удалось инициализировать БД:", err)
	}

	webDir := "./web"

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	api.Init()

	addr := ":7540"

	port := os.Getenv("TODO_PORT")
	if port != "" {
		addr = ":" + port
	}

	log.Printf("server started on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
