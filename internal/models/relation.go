package models

// Relation represents the relationship between locations and concert dates for an artist.
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// RelationResponse represents the full response from the relation API.
type RelationResponse struct {
	Index []Relation `json:"index"`
}
