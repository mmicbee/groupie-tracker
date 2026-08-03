package main

import (
	"log"
	"net/http"

	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/services"
)

func main() {
	// 1. Initialize concrete service instances
	artistService := services.NewArtistService()
	searchService := services.NewSearchService(artistService)

	// 2. Initialize handlers with service dependencies (no pointers needed for interfaces!)
	h := handlers.NewHandler(artistService, searchService)

	// 3. Setup router & static files
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/artist", h.Artist)
	mux.HandleFunc("/search", h.Search)

	log.Println("[INFO] Starting server on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("[FATAL] Server failed to start: %v", err)
	}
}