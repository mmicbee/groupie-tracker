package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

<<<<<<< Updated upstream
// artists handles incoming http requests for retrieving a specific artist's details
=======
// Artist handles incoming HTTP requests for retrieving a specific artist's details
>>>>>>> Stashed changes
func (h *Handler) Artist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}
<<<<<<< Updated upstream
	// etract the artis id parameter from ht URL query string
=======

	// Extract the artist id parameter from the URL query string
>>>>>>> Stashed changes
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Missing ID")
		return
	}

	// Convert the ID from string to an integer and ensure it is a positive number
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Invalid ID")
		return
	}
<<<<<<< Updated upstream
	// Fetch Artist data from the backend service.
=======

	// Fetch Artist data using h.ArtistService
>>>>>>> Stashed changes
	artistData, err := h.ArtistService.GetArtistDetails(id)
	if err != nil {
		log.Printf("[ERROR] Artist details fetch failed for ID %d: %v", id, err)
		RenderError(w, http.StatusNotFound, "404 Artist Not Found")
<<<<<<< Updated upstream
		return
	}
	// Execute the template and parse the artist data to the frontend
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/artist.html")
	if err != nil {
		w.Write([]byte("Artist Page for ID" + idStr + " -Routing works!"))
=======
>>>>>>> Stashed changes
		return
	}

	// Execute the template and parse the artist data to the frontend
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/artist.html")
	if err != nil {
		w.Write([]byte("Artist Page for ID " + idStr + " - Routing works!"))
		return
	}

	// Execute specific layout template block and pass the data.
	if err := tmpl.ExecuteTemplate(w, "layout", artistData); err != nil {
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
<<<<<<< Updated upstream

}
=======
}
>>>>>>> Stashed changes
