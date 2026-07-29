package main

import (
	"log"
	"net/http"
	"groupie-tracker/internal/services"
)

func main() {
// Initialize services
artistService := services.NewArtistService()

// Initialize Handlers with Service dependancy
applications := handlers.NewHandler(artistService)

// set up router 
mux := router.SetupRoutes(appsHandlers)

log.Println("[INFO] Sever listening on http://localhost:8080...")
err := http.ListenAndServe(":8080", mux)
if err != nil {
		log.Fatalf("[FATAL] server crashed: %v", err)
	}
}