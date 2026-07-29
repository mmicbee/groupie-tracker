package router

import (
	"net/http"
	"groupie-tracker/internal/handlers"
)

func SetupRoutes(h *handlers.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	// startic asset file server
	fileServer := http.FileServer(http.Dir("./ static"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/artist", h.Artist)

	return mux
}