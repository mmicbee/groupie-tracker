package services

import (
	"fmt"
	"strings"

	"groupie-tracker/internal/client"
	"groupie-tracker/internal/models"
)

// SearchArtists searches artists by name.
func SearchArtists(query string) ([]models.Artist, error) {
	// Get all artists.
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	var results []models.Artist

	// Convert the search query to lowercase.
	query = strings.ToLower(query)

	// Search through all artists.
	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			results = append(results, artist)
		}
	}

	return results, nil
}

// SearchArtistsByMember searches artists by member name.
func SearchArtistsByMember(query string) ([]models.Artist, error) {
	// Get all artists.
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	var results []models.Artist

	// Convert the search query to lowercase.
	query = strings.ToLower(query)

	// Search through every artist and their members.
	for _, artist := range artists {
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				results = append(results, artist)
				break // Avoid adding the same artist twice.
			}
		}
	}

	return results, nil
}

// SearchArtistsByAlbum searches artists by first album.
func SearchArtistsByAlbum(query string) ([]models.Artist, error) {
	// Get all artists.
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	var results []models.Artist

	// Convert the search query to lowercase.
	query = strings.ToLower(query)

	// Search through all artists by first album.
	for _, artist := range artists {
		if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			results = append(results, artist)
		}
	}

	return results, nil
}

// SearchArtistsByCreationYear searches artists by creation year.
func SearchArtistsByCreationYear(query string) ([]models.Artist, error) {
	// Get all artists.
	artists, err := client.GetArtists()
	if err != nil {
		return nil, err
	}

	var results []models.Artist

	// Search through all artists by creation year.
	for _, artist := range artists {
		if fmt.Sprintf("%d", artist.CreationDate) == query {
			results = append(results, artist)
		}
	}

	return results, nil
}
