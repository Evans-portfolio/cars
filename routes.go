package main

import (
	"net/http"
	"cars/handlers"
)

// Routes sets up all the HTTP routes for the application
func Routes() {
	// Create a FileServer to serve static files from the "static" directory
	fs := http.FileServer(http.Dir("static"))

	// Register a handler for the "/static/" path, stripping the "/static/" prefix from the URL
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Main page
	http.HandleFunc("/", handlers.IndexHandler)
	
	// Comparison related endpoints
	http.HandleFunc("/toggle-compare", handlers.ToggleCompareHandler)
	http.HandleFunc("/clear-compare", handlers.ClearCompareHandler)
	http.HandleFunc("/compare", handlers.ComparePageHandler)

	// View car details and save preference
	http.HandleFunc("/view", handlers.ViewCarHandler)

	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// Send an HTTP 404 Not Found response.
		http.NotFound(w, r) // Response 404 so that the browser does not make a useless request again
	})
	http.HandleFunc("/remove-filter", handlers.RemoveFilterHandler)


}