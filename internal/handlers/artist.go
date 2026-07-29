package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)
func (h *Handler) Artist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Missing ID")
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Invalid ID")
		return
	}
}