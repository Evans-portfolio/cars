package handlers

import (
	"net/http"
)

// Routes sets up all the HTTP routes for the application
func Routes() {
	// Create a FileServer to serve static files from the "static" directory
	fs := http.FileServer(http.Dir("static"))

	// Register a handler for the "/static/" path, stripping the "/static/" prefix from the URL
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Main page
	http.HandleFunc("/", IndexHandler)
	
	// Comparison related endpoints
	http.HandleFunc("/toggle-compare", ToggleCompareHandler)
	http.HandleFunc("/clear-compare", ClearCompareHandler)
	http.HandleFunc("/compare", ComparePageHandler)

	// View car details and save preference
	http.HandleFunc("/car-detail", ViewCarHandler)

	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// Send an HTTP 404 Not Found response.
		http.NotFound(w, r) // Response 404 so that the browser does not make a useless request again
	})
	http.HandleFunc("/remove-filter", RemoveFilterHandler)


}