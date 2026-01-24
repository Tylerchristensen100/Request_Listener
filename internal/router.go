package internal

import (
	"net/http"

	"github.com/tylerchristensen100/request_listener/internal/handlers"
)

func Router() *http.ServeMux {
	r := http.NewServeMux()

	r.HandleFunc("/index", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./app/dist/index.html")
	})

	fs := http.FileServer(http.Dir("./app/dist"))
	r.Handle("/static/", http.StripPrefix("/static/", fs))

	r.HandleFunc("/ws", handlers.WebSocketHandler)

	r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.HandleFunc("/", handlers.RequestListener)

	return r
}
