package handlers

import (
	"bytes"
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

	// 4. Wrap results in HomePageData so .Artists exists for index.html
	data := HomePageData{
		Artists: results,
	}

	// 5. Parse templates
	tmpl, err := template.ParseFiles(
	templatePath("layout.html"),
	templatePath("index.html"),
	)
	if err != nil {
		log.Printf("[ERROR] Template parsing failed: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// 6. Execute template into buffer first to prevent superfluous WriteHeader calls
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("[ERROR] Template execution failed: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}