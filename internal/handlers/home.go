package handlers

import (
<<<<<<< HEAD
	"groupie-tracker/internal/services"
	"html/template"
	"log"
	"net/http"
)

// Handle structural wrapper containing application dependancies
type Handler struct {
	ArtistService services.ArtistService
	SearchService services.SearchService
}

// NeeHandler initializes a new handler instance with injected services
func NewHandler(s services.Service) *Handler {
	return &Handler{Service: s}
}

// Home handles incomming HTTP requests for the main landing page.
=======
	"bytes"
	"html/template"
	"log"
	"net/http"

	"groupie-tracker/internal/models"
)

type HomePageData struct {
	Artists []models.Artist
}

>>>>>>> feature/project-setup
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	// 1. Check correct URL path
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "404 Page Not Found")
		return
	}

	// 2. Check HTTP Method
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	// 3. Fetch data
	artists, err := h.ArtistService.GetAllArtists()
	if err != nil {
		log.Printf("[ERROR] Failed to load home page artists: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// 4. Wrap slice in struct for index.html's {{range .Artists}}
	data := HomePageData{
		Artists: artists,
	}

	// 5. Parse templates
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/index.html")
	if err != nil {
		log.Printf("[ERROR] Failed to parse home templates: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
<<<<<<< HEAD
}

=======

	// 6. Buffer execution to catch errors prior to headers being sent
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("[ERROR] Failed to execute home template: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// Output result
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}
>>>>>>> feature/project-setup
