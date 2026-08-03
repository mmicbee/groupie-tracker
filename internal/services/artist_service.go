package services

import (
	"fmt"
	"log"

	"groupie-tracker/internal/client"
	"groupie-tracker/internal/models"
)

// ArtistService defines interface for artist operations
type ArtistService interface {
	GetAllArtists() ([]models.Artist, error)
	GetArtistDetails(id int) (*models.ArtistPageData, error)
	GetArtistByID(id int) (*models.Artist, error)
	ArtistExists(id int) (bool, error)
}

type artistService struct{}

func NewArtistService() ArtistService {
	return &artistService{}
}

func (s *artistService) GetAllArtists() ([]models.Artist, error) {
	return client.GetArtists()
}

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

func (s *artistService) GetArtistDetails(id int) (*models.ArtistPageData, error) {
	artist, err := s.GetArtistByID(id)
	if err != nil {
		return nil, err
	}

	relationsResp, err := client.GetRelations()
	var relationsMap map[string][]string

	if err != nil {
		log.Printf("[WARN] Failed to fetch relations for artist %d: %v", id, err)
	} else {
		for _, rel := range relationsResp.Index {
			if rel.ID == id {
				relationsMap = rel.DatesLocations
				break
			}
		}
	}

	pageData := &models.ArtistPageData{
		Artist:    *artist,
		Relations: relationsMap,
	}

	return pageData, nil
}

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
