package services

import (
	"fmt"
	"groupie-tracker/internal/client"
	"groupie-tracker/internal/models"
)

// GetAllArtists returns all artists from the API.
func GetAllArtists() ([]models.Artist, error) {
	return client.GetArtists()
}

// GetArtistByID returns a single artist by their ID.
func GetArtistByID(id int) (*models.Artist, error) {
	// Get all artists from the client.
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	// Look for the artist with the matching ID.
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

