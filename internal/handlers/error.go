package handlers

import (
	"html/template"
	"log"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	StatusMsg  string
}

// Render Error handles custom error templates with plain-text fallback
func RenderError(w http.ResponseWriter, statusCode int, statusMsg string) {
	w.WriteHeader(statusCode)
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/error.html")
	if err != nil {
		// Fallback to standard text if templates aren'nt ready yet
		log.Printf("[ERROR] Could not load error template: %v)", err)
		http.Error(w, statusMsg, statusCode)
		return
	}
	data := ErrorData{
		StatusCode: statusCode,
		StatusMsg:  statusMsg,
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("[ERROR] Could not execute error template: %v", err)
		http.Error(w, statusMsg, statusCode)
	}

}
