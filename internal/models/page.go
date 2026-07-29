package models

// Page holds the data passed from GO to HTML templates.
type Page struct {
	Title   string
	Artists []Artist
}
