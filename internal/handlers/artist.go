package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func (h *Handler) Artist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return // MUST RETURN
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Invalid Artist ID")
		return // MUST RETURN
	}

	artistData, err := h.ArtistService.GetArtistDetails(id)
	if err != nil {
		log.Printf("[ERROR] Failed to get artist details for ID %d: %v", id, err)
		RenderError(w, http.StatusNotFound, "404 Artist Not Found")
		return // MUST RETURN
	}

	tmpl, err := template.ParseFiles(
	templatePath("layout.html"),
	templatePath("artist.html"),
	)
	if err != nil {
		log.Printf("[ERROR] Failed to parse artist templates: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return // MUST RETURN
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", artistData); err != nil {
		log.Printf("[ERROR] Failed to execute artist template: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return // MUST RETURN
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}
