package handlers

import (
	"groupie-tracker/internal/services"
)

type Handler struct {
	// Remove the '*' before services.ArtistService and services.SearchService
	ArtistService services.ArtistService
	SearchService services.SearchService
}

func NewHandler(artistSvc services.ArtistService, searchSvc services.SearchService) *Handler {
	return &Handler{
		ArtistService: artistSvc,
		SearchService: searchSvc,
	}
}