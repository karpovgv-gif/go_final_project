package server

import (
	"net/http"

	"github.com/karpovgv-gif/go_final_project/pkg/api"
)

func New() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("./web")))

	api.Init(mux)

	return mux
}
