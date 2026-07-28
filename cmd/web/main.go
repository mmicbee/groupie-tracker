package main

import (
	"log"
	"net/http"
)

func main() {
// Initialize services
artistService := service.NewArtistService()

// Initialize Handlers with Service dependancy
applications := handlers.NewHandler(artistService)

// set up router 
mux := router.SetupRoutes(appsHandlers)


}