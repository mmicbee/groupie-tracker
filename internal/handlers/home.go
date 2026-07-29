package handlers

import (
	"html/template"
	"log"
	"net/http"
	"groupie-tracker/internal/services"
)
// Handle structural wrapper containing application dependancies
type Handler struct {
	Service services.Service
}
// NeeHandler initializes a new handler instance with injected services
func NewHandler(s services.Service) *Handler {
	return &Handler{Service: s}
}
// Home handles incomming HTTP requests for the main landing page.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	//Guard stric URL path check to prevent /unknown from serving  the home page).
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
}