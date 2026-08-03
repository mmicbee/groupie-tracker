package handlers

import (
	"html/template"
	"log"
	"net/http"

	"groupie-tracker/internal/services"
	"groupie-tracker/internal/models"
)

// Handler holds application dependencies like services.
type Handler struct {
	ArtistService services.ArtistService
	SearchService services.SearchService
}

<<<<<<< Updated upstream
// NewHandler initializes a new handler instance with injected services.
=======
>>>>>>> Stashed changes
func NewHandler(artistSvc services.ArtistService, searchSvc services.SearchService) *Handler {
	return &Handler{
		ArtistService: artistSvc,
		SearchService: searchSvc,
	}
}

// Home handles incoming HTTP requests for the main landing page.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	// Strict URL path check to prevent catch-all routing (e.g., /unknown) from serving home.
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "404 Page Not Found")
		return
	}

	// HTTP method check
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}
<<<<<<< Updated upstream

	// Fetch artists using h.ArtistService
=======
>>>>>>> Stashed changes
	artists, err := h.ArtistService.GetAllArtists()
	if err != nil {
		log.Printf("[ERROR] Failed to fetch artists: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/index.html")
	if err != nil {
		w.Write([]byte("Home Page - Routing Works!"))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", artists); err != nil {
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
}
