package main

import (
	"log"
	"net/http"

	"groupie-tracker/internal/handlers"
	"groupie-tracker/internal/router"
	"groupie-tracker/internal/services"
	"groupie-tracker/internal/router"
	"groupie-tracker/internal/handlers"

)

func main() {
<<<<<<< Updated upstream
	// Initialize services
	artistService := services.NewArtistService()
	searchService := services.NewSearchService(artistService)

	// Inject services into handlers
	appHandlers := handlers.NewHandler(artistService, searchService)

	// Set up router
	mux := router.SetupRoutes(appHandlers)
=======
// Initialize services
artistService := services.NewArtistService()
searchService := services.NewSearchService()

// Initialize Handlers with Service dependancy
appHandlers := handlers.NewHandler(artistService, searchService)
// set up router 
mux := router.SetupRoutes(appsHandlers)
>>>>>>> Stashed changes

	log.Println("[INFO] Starting server on http://localhost:8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("[FATAL] Could not start server: %v", err)
	}
}
