package handlers

import (
	"cars/helpers"
	"html/template"
	"log"
	"net/http"
)

// main router
func Routes() {

	// Create a FileServer to serve static files from the "static" directory.
	fs := http.FileServer(http.Dir("static"))

	// Register a handler for the "/static/" path, stripping the "/static/" prefix from the URL.
	http.Handle("/static/", http.StripPrefix("/static/", fs))


	http.HandleFunc("/", indexHandler)
}

// Handling index
func indexHandler(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		// If there's an error parsing the template, log it and send an HTTP 500 Internal Server Error response.
		log.Println("Template loading error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	// This struct sends some default values to the template.
	data := helpers.PageData{
		Title:      helpers.DefaultPageData.Title,
		StatusCode: http.StatusOK, // Set the status code to 200 OK.
	}

	// Execute the parsed template, writing the output to the http.ResponseWriter.
	// This function fills the template with the provided data and writes the resulting HTML to the response.
	err = tmpl.Execute(w, data)
	if err != nil {
		// If there's an error executing the template.
		log.Println("Template execution error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}
