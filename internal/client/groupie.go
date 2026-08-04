package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"groupie-tracker/internal/models"
)

// BaseURL is the root URL of the Groupie Tracker API.
const BaseURL = "https://groupietrackers.herokuapp.com/api"

// httpClient configures a custom HTTP client with an explicit timeout
// to prevent hanging when external services are slow or cold-starting.
var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

// fetchAndDecode is a generic helper function to execute GET requests and decode JSON.
func fetchAndDecode(endpoint string, target interface{}) error {
	url := BaseURL + endpoint
	resp, err := httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("network error fetching %s: %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code %d for %s", resp.StatusCode, endpoint)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("failed to decode response for %s: %w", endpoint, err)
	}

	return nil
}

// GetArtists fetches all artists from the API.
func GetArtists() ([]models.Artist, error) {
	var artists []models.Artist
	if err := fetchAndDecode("/artists", &artists); err != nil {
		return nil, fmt.Errorf("failed to fetch artists: %w", err)
	}
	return artists, nil
}

// GetLocations fetches all locations from the API.
func GetLocations() (models.LocationResponse, error) {
	var locations models.LocationResponse
	if err := fetchAndDecode("/locations", &locations); err != nil {
		return locations, fmt.Errorf("failed to fetch locations: %w", err)
	}
	return locations, nil
}

// GetDates fetches all concert dates from the API.
func GetDates() (models.DateResponse, error) {
	var dates models.DateResponse
	if err := fetchAndDecode("/dates", &dates); err != nil {
		return dates, fmt.Errorf("failed to fetch dates: %w", err)
	}
	return dates, nil
}

// GetRelations fetches all relations from the API.
func GetRelations() (models.RelationResponse, error) {
	var relations models.RelationResponse
	if err := fetchAndDecode("/relation", &relations); err != nil {
		return relations, fmt.Errorf("failed to fetch relations: %w", err)
	}
	return relations, nil
}