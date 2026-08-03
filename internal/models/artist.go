package models

// Artist represents one artist or band returned by the Groupie Tracker API.
// this struct(a custom data type) is a blueprint
type Artist struct {
<<<<<<< Updated upstream
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Members      []string `json:"members"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
=======

	ID int 				`json:"id"`
	Name string 		`json:"name"`
	Image string		`json:"image"`
	CreationDate int 	`json:"creationDate"`
	FirstAlbum string 	`json:"firstAlbum"`
	Members []string 	`json:"members"`
	Locations string 	`json:"locations"`
	ConcertDates string `json:"concertDates"`
	Relations string 	`json:"relations"`
>>>>>>> Stashed changes
}
