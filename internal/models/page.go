package models

// HomePageData passes data to index.html
type HomePageData struct {
	Artists []Artist
}

// ArtistPageData consolidates artist details, locations, dates, and relations for artist.html
type ArtistPageData struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relations map[string][]string // Maps location (e.g., "dallas-usa") -> []string of dates
}
