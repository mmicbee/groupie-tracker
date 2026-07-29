package models

// Date represents a single artist's concert dates.
type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

// DateResponse represents the full response from the dates API.
type DateResponse struct {
	Index []Date `json:"index"`
}
