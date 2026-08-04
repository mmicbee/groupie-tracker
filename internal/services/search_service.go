package services

import (
	"strconv"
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

// SearchArtists performs case-insensitive filtering on name, members, dates, and album
func (s *searchService) SearchArtists(query string) ([]models.Artist, error) {
	allArtists, err := s.artistService.GetAllArtists()
	if err != nil {
		return nil, err
	}

	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return allArtists, nil
	}

	var matches []models.Artist

	for _, artist := range allArtists {
		if isMatch(artist, query) {
			matches = append(matches, artist)
		}
	}

	return matches, nil
}

// Helper function to check if query matches any artist field
func isMatch(artist models.Artist, query string) bool {
	// 1. Check Artist Name
	if strings.Contains(strings.ToLower(artist.Name), query) {
		return true
	}

	// 2. Check Creation Date
	if strings.Contains(strconv.Itoa(artist.CreationDate), query) {
		return true
	}

	// 3. Check First Album Date
	if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
		return true
	}

	// 4. Check Member Names
	for _, member := range artist.Members {
		if strings.Contains(strings.ToLower(member), query) {
			return true
		}
	}

	return false
}