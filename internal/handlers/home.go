package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"groupie-tracker/internal/models"
)

type HomePageData struct {
	Artists []models.Artist
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "404 Page Not Found")
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	artists, err := h.ArtistService.GetAllArtists()
	if err != nil {
		log.Printf("[ERROR] Failed to load home page artists: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	data := HomePageData{
		Artists: artists,
	}

	tmpl, err := template.ParseFiles(
	templatePath("layout.html"),
	templatePath("index.html"),
	)
	if err != nil {
		log.Printf("[ERROR] Failed to parse home templates: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("[ERROR] Failed to execute home template: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}