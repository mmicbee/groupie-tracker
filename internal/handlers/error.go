package handlers

import (
	"html/templates"
	"log"
	"net/http"
)

type ErrorData struct {
	StatusCOde	int
	StatusMsg	string
}
// Render Error handles custom error templates with plain-text fallback
func RenderError(w http.ResponseWriter, statusCode int, statusMsg string) {
	w.WriteHeader(statusCode)
	tmpl, err := templates.ParseFiles("templates/layout.html", "templates/error.html")
	if err != nil {
		// Fallback to standard text if templates aren'nt ready yet
		log.Printf("[ERROR] Could not load error template: %v)", err)
		http.Error(w, statusMsg, statusCode)
		return
	}

}