package handlers

import (
	"net/http"
	//"cars/helpers"

)
/*
// ErrorHandler handles requests to the error page
func ErrorHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "An error occurred", http.StatusInternalServerError)
}*/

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
	/*
	http.HandleFunc("/error.html", func(w http.ResponseWriter, r *http.Request) {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "An error occurred")
	})*/
	// View car details and save preference
	http.HandleFunc("/view-car", ViewCarHandler)

	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// Send an HTTP 404 Not Found response.
		http.NotFound(w, r) // Response 404 so that the browser does not make a useless request again
})

}