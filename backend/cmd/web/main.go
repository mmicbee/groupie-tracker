package main

import (
	"log"
	"net/http"
	"time"
	"groupie-tracker/internal/api"
	"groupie-tracker/internal/handlers"
)

func main() {
	// 1. Initialize dependencies
	apiClient := api.NewClient("https://groupietrackers.herokuapp.com/api", 10*time.Second)
	appHandlers := handlers.New(apiClient)

	// 2. Create the router
	mux := http.NewServeMux()

	// 3. Register static files route
	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	// Register static files route

	mux.HandleFunc("/", appHandlers.Home)
	mux.HandleFunc("/artist", appHandlers.ArtistDetail)
}