package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	StatusMsg  string
}

// RenderError handles custom error templates with plain-text fallback
func RenderError(w http.ResponseWriter, statusCode int, statusMsg string) {
	//1. Set the response header code immediately (only once)
	w.WriteHeader(statusCode)

		//2. select the correct template based on the status code
		errorTemplate := "templates/500.html"
		if statusCode == http.StatusNotFound {
			errorTemplate = "templates/404.html"
		}

		//3. Parse templates
	tmpl, err := template.ParseFiles("templates/layout.html", errorTemplate)
	if err != nil {
		log.Printf("[ERROR] Could not load error template: %v)", err)
		// Do not use http.error here because it calls WriteHeader again.
		// Write the text directly to response writer.
		fmt.Fprintf(w, "%d - %s", statusCode, statusMsg)
		return
	}

	data := ErrorData{
		StatusCode: statusCode,
		StatusMsg:  statusMsg,
	}
	//4. Render the template
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("[ERROR] Could not execute error template: %v", err)
		// Print plain text directly since headers are already written
		fmt.Fprintf(w, "%d - %s", statusCode, statusMsg)
	}

}
