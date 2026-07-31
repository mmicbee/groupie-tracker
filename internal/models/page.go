package models

// HomePageData passes the artist slice to index.html
type HomePageData struct {
	Artists []Artist
}

// ArtistPageData passes full artist details and relation mapping to artist.html
type ArtistPageData struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relations map[string][]string // Maps location (e.g., "dallas-usa") -> []string of dates
}
