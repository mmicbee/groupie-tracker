package handlers

import (
	"groupie-tracker/internal/services"
)

// Handler holds dependencies for HTTP routing and logic execution
type Handler struct {
	ArtistService services.ArtistService
	SearchService services.SearchService
}

// NewHandler initializes a new Handler with required service dependencies
func NewHandler(artistSvc services.ArtistService, searchSvc services.SearchService) *Handler {
	return &Handler{
		ArtistService: artistSvc,
		SearchService: searchSvc,
	}
}