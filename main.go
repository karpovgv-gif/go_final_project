package main

import (
	"log"
	"net/http"
	"os"

	"github.com/karpovgv-gif/go_final_project/pkg/db"
	"github.com/karpovgv-gif/go_final_project/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal("Не удалось инициализировать БД:", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Ошибка закрытия БД: %v", err)
		}
	}()

	addr := ":7540"

	if port := os.Getenv("TODO_PORT"); port != "" {
		addr = ":" + port
	}

	handler := server.New()

	log.Printf("server started on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Printf("Ошибка сервера: %v", err)
		os.Exit(1)
	}
}
