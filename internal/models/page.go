package models

<<<<<<< Updated upstream
// HomePageData passes the artist slice to index.html
=======
// HomePageData passes data to index.html
>>>>>>> Stashed changes
type HomePageData struct {
	Artists []Artist
}

<<<<<<< Updated upstream
// ArtistPageData passes full artist details and relation mapping to artist.html
=======
// ArtistPageData consolidates artist details, locations, dates, and relations for artist.html
>>>>>>> Stashed changes
type ArtistPageData struct {
	Artist    Artist
	Locations []string
	Dates     []string
<<<<<<< Updated upstream
	Relations map[string][]string // Maps location (e.g., "dallas-usa") -> []string of dates
}
=======
	Relations map[string][]string // e.g., "texas-usa": ["08-11-2019", "09-11-2019"]
}
>>>>>>> Stashed changes
