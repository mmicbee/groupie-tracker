package handlers

import (
	"html/template"
	"log"
	"net/http"

	"groupie-tracker/internal/services"
)

// Handler holds application dependencies like services.
type Handler struct {
	ArtistService services.ArtistService
	SearchService services.SearchService
}

// NewHandler initializes a new handler instance with injected services.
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

	// Fetch artists using h.ArtistService
	artists, err := h.ArtistService.GetAllArtists()
	if err != nil {
		log.Printf("[ERROR] Failed to fetch artists: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	tmpl, err := template.ParseFiles("templates/layout.html", "templates/index.html")
	if err != nil {
		log.Printf("[ERROR] Failed  to parse home templates: %v", err)
		// Cleanly delegate to your centralized error system
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", artists); err != nil {
		log.Printf("[ERROR] Failed to execute home template: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
}
