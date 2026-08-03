package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

type ErrorPageData struct {
	StatusCode int
	Message    string
}

// RenderError renders custom error pages safely.
func RenderError(w http.ResponseWriter, statusCode int, message string) {
	// Parse layout and error template
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/error.html")
	if err != nil {
		log.Printf("[ERROR] Could not parse error templates: %v", err)
		http.Error(w, message, statusCode)
		return
	}

	data := ErrorPageData{
		StatusCode: statusCode,
		Message:    message,
	}

	// 1. Buffer the template rendering into memory first
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("[ERROR] Could not execute error template: %v", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 2. Set headers and write status code EXACTLY ONCE
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	// 3. Output the buffered HTML
	_, _ = buf.WriteTo(w)
}
