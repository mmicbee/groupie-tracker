package models

// Location represents the location information returned by the Groupie Tracker API.
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}
