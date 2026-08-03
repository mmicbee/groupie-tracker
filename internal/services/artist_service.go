package services

import (
	"fmt"
	"groupie-tracker/internal/client"
	"groupie-tracker/internal/models"
)
type ArtistService struct {
    // fields
	GetAllArtists() ([]models.Artist, error)
    GetArtistDetails(id int) (models.ArtistPageData, error)
}

<<<<<<< Updated upstream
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
=======
// Capital 'N' makes it visible/exported to main.go
func NewArtistService() *ArtistService {
    return &ArtistService{}
}
// GetAllArtists returns all artists from the API.
func GetAllArtists() ([]models.Artist, error) {
>>>>>>> Stashed changes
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

	return nil, fmt.Errorf("artist with ID %d not found", id)
}

// GetArtistDetails fetches and constructs the full ArtistPageData for artist.html
func (s *artistService) GetArtistDetails(id int) (models.ArtistPageData, error) {
	artist, err := s.GetArtistByID(id)
	if err != nil {
		return models.ArtistPageData{}, err
	}

	// Stashing artist into PageData structure for the handler
	pageData := models.ArtistPageData{
		Artist: *artist,
	}

	return pageData, nil
}

// ArtistExists checks whether an artist with the given ID exists
func (s *artistService) ArtistExists(id int) (bool, error) {
	artists, err := client.GetArtists()
	if err != nil {
		return false, err
	}

	for _, artist := range artists {
		if artist.ID == id {
			return true, nil
		}
	}

	return false, nil
}
