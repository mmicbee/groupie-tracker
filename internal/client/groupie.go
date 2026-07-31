package client

import (
	"encoding/json" //used to convert JSON from the API into GO structs
	"fmt"
	"net/http" //used to send HTTP requests

	"groupie-tracker/internal/models"
)

// BaseURL is the root URL of the Groupie Tracker API.
const BaseURL = "https://groupietrackers.herokuapp.com/api"

// GetArtists fetches all artists from the API.
func GetArtists() ([]models.Artist, error) {
	// Send a GET request to the artists endpoint.
	response, err := http.Get(BaseURL + "/artists")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch artists: %w", err)
	}
	defer response.Body.Close()

	// Check if the request was successful.
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	// Store the decoded artists.
	var artists []models.Artist

	// Decode the JSON response into the artists slice.
	if err := json.NewDecoder(response.Body).Decode(&artists); err != nil {
		return nil, fmt.Errorf("failed to decode artists: %w", err)
	}

	return artists, nil
}

// GetLocations fetches all locations from the API.
func GetLocations() (models.LocationResponse, error) {
	// Variable to store the API response.
	var locations models.LocationResponse

	// Send a GET request to the locations endpoint.
	response, err := http.Get(BaseURL + "/locations")
	if err != nil {
		return locations, fmt.Errorf("failed to fetch locations: %w", err)
	}
	defer response.Body.Close()

	// Check if the request was successful.
	if response.StatusCode != http.StatusOK {
		return locations, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	// Decode the JSON response into the LocationResponse struct.
	if err := json.NewDecoder(response.Body).Decode(&locations); err != nil {
		return locations, fmt.Errorf("failed to decode locations: %w", err)
	}

	return locations, nil
}

// GetDates fetches all concert dates from the API.
func GetDates() (models.DateResponse, error) {
	// Variable to store the API response.
	var dates models.DateResponse

	// Send a GET request to the dates endpoint.
	response, err := http.Get(BaseURL + "/dates")
	if err != nil {
		return dates, fmt.Errorf("failed to fetch dates: %w", err)
	}
	defer response.Body.Close()

	// Check if the request was successful.
	if response.StatusCode != http.StatusOK {
		return dates, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	// Decode the JSON response into the DateResponse struct.
	if err := json.NewDecoder(response.Body).Decode(&dates); err != nil {
		return dates, fmt.Errorf("failed to decode dates: %w", err)
	}

	return dates, nil
}

// GetRelations fetches all relations from the API.
func GetRelations() (models.RelationResponse, error) {
	// Variable to store the API response.
	var relations models.RelationResponse

	// Send a GET request to the relation endpoint.
	response, err := http.Get(BaseURL + "/relation")
	if err != nil {
		return relations, fmt.Errorf("failed to fetch relations: %w", err)
	}
	defer response.Body.Close()

	// Check if the request was successful.
	if response.StatusCode != http.StatusOK {
		return relations, fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}

	// Decode the JSON response into the RelationResponse struct.
	if err := json.NewDecoder(response.Body).Decode(&relations); err != nil {
		return relations, fmt.Errorf("failed to decode relations: %w", err)
	}

	return relations, nil
}
