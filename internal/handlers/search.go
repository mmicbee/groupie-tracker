package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

<<<<<<< Updated upstream
// Search handles HTTP requests for artist search and filtering.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	// 1. HTTP method check (Search only responds to GET)
=======
// Search handles GET /search?q=query
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	// Guard 1: HTTP Method check (reject POST, PUT, DELETE, etc.)
>>>>>>> Stashed changes
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

<<<<<<< Updated upstream
	// 2. Extract query parameter (e.g., /search?q=queen)
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	// If empty query, redirect back to home or handle gracefully
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// 3. Perform search via SearchService
	results, err := h.SearchService.SearchArtists(query)
	if err != nil {
		log.Printf("[ERROR] Search failed for query '%s': %v", query, err)
=======
	// Extract search query string
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	// If query is empty, we can either render the search page with all artists or an empty state
	// Fetch search results from the search service layer
	searchResults, err := h.SearchService.Search(query)
	if err != nil {
		log.Printf("[ERROR] Search execution failed for query '%s': %v", query, err)
>>>>>>> Stashed changes
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

<<<<<<< Updated upstream
	// 4. Render templates with search results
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
=======
	// Prepare data structure for Developer 3's template
	data := struct {
		Query   string
		Results interface{}
	}{
		Query:   query,
		Results: searchResults,
	}

	// Load & render template
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/search.html")
	if err != nil {
		log.Printf("[ERROR] Template parse failed for search: %v", err)
		// Fallback for testing before Developer 3 finishes templates
		w.Write([]byte("Search Handler Works! Query: " + query))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("[ERROR] Template execution failed for search: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
	}
}
>>>>>>> Stashed changes
