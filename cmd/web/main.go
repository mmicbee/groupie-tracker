package main

import (
	"log"
	"net/http"

	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/services"
)

func main() {
	// 1. Initialize services
	artistService := services.NewArtistService()
	// NOTE: If NewArtistService handles search, use it below. 
	// If a separate search service is needed, initialize it here.

	// 2. Initialize handlers with service dependencies
	h := handlers.NewHandler(artistService)

	// 3. Setup routes
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", h.Home)git 
	mux.HandleFunc("/artist", h.Artist)
	mux.HandleFunc("/search", h.Search)

	// 4. Start server
	log.Println("[INFO] Server listening on http://localhost:8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("[FATAL] Server crashed: %v", err)
	}
}
