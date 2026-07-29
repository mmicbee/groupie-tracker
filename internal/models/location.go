package models

// Location represents a single artist's concert locations.
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

// LocationResponse represents the full response from the locations API.
type LocationResponse struct {
	Index []Location `json:"index"`
}
