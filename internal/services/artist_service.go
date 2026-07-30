package services

import (
	"fmt"
	"groupie-tracker/internal/client"
	"groupie-tracker/internal/models"
)

// 1. Interface expected by main.go and handlers
type ArtistService interface {
	GetAllArtists() ([]models.Artist, error)
	GetArtistDetails(id int) (models.ArtistPageData, error)
	GetArtistByID(id int) (*models.Artist, error)
	ArtistExists(id int) (bool, error)
}

// 2. Concrete struct implementation
type artistService struct{}

// 3. Constructor function expected by main.go
func NewArtistService() ArtistService {
	return &artistService{}
}

// GetAllArtists fetches all artists from the client API
func (s *artistService) GetAllArtists() ([]models.Artist, error) {
	return client.GetArtists()
}

// GetArtistByID returns a single artist by ID
func (s *artistService) GetArtistByID(id int) (*models.Artist, error) {
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	for _, artist := range artists {
		if artist.ID == id {
			return &artist, nil
		}
	}

	// No artist found with the given ID.
	return nil, fmt.Errorf("artist with ID %d not found", id)
}

// ArtistExists checks whether an artist with the given ID exists.
func ArtistExists(id int) (bool, error) {
	// Get all artists.
	artists, err := client.GetArtists()
	if err != nil {
		return false, err
	}

	// Check if the artist exists.
	for _, artist := range artists {
		if artist.ID == id {
			return true, nil
		}
	}

	return false, nil
}

