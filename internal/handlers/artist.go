package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"groupie-tracker/internal/models"
)

// artists handles incoming http requests for retrieving a specific artist's details
func (h *Handler) Artist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}
	// etract the artis id parameter from ht URL query string
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Missing ID")
		return
	}
	// convert the ID from string to an integer and ensure it is a positive number
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Invalid ID")
		return
	}
	// Fetch Artist data from the backend service.
	artistData, err := h.ArtistService.GetArtistDetails(id)
	if err != nil {
		log.Printf("[ERROR] Artist details fetch failed for ID %d: %v", id, err)
		RenderError(w, http.StatusNotFound, "404 Artist Not Found")
		return
	}
	// Execute the template and parse the artist data to the frontend
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/artist.html")
	if err != nil {
		log.Printf("[ERROR] Failed to parse artist templates: %v", err)
		// Cleanly delegate to your centralized error system
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
// fix :maps whatever data struct for the frontend expectation
	templateData := struct {
		Artist  models.Artist
		Relation map[string][]string
	}{
		Artist: artistData.Artist,
		Relation: artistData.Relations,
	}
	// Execute specific layout template block and pass the data.
	if err := tmpl.ExecuteTemplate(w, "layout", templateData); err != nil {
		log.Printf("[ERROR] Failed to excute artist template: %v", err)
		return
	}

}
