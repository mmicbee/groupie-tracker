package services

import (
	"strings"

	"groupie-tracker/internal/models"
)

// SearchService defines search capabilities
type SearchService interface {
	SearchArtists(query string) ([]models.Artist, error)
}

type searchService struct {
	artistService ArtistService
}

// NewSearchService initializes search logic using ArtistService data
func NewSearchService(artistSvc ArtistService) SearchService {
	return &searchService{
		artistService: artistSvc,
	}
}

// SearchArtists performs basic case-insensitive filtering on artist names
func (s *searchService) SearchArtists(query string) ([]models.Artist, error) {
	allArtists, err := s.artistService.GetAllArtists()
	if err != nil {
		return nil, err
	}

	query = strings.ToLower(query)
	var matches []models.Artist

	for _, artist := range allArtists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			matches = append(matches, artist)
		}
	}

	return matches, nil
}
