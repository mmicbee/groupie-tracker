package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

// Search handles HTTP requests for artist search and filtering.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	// 1. Guard: Method check
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	// 2. Extract query parameter
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	// Empty query redirects home
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// 3. Search via SearchService
	results, err := h.SearchService.SearchArtists(query)
	if err != nil {
		log.Printf("[ERROR] Search failed for query '%s': %v", query, err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// 4. Render template
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/index.html")
	if err != nil {
		log.Printf("[ERROR] Template parsing failed: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", results); err != nil {
		log.Printf("[ERROR] Template execution failed: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}
}
