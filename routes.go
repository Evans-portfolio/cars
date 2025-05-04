package main

import (
	"cars/handlers"
	"cars/helpers"
	"net/http"
)

// Routes sets up all the HTTP routes for the application
func Routes() {

	// Creating custom multiplexer for better error handling.
	mux := http.NewServeMux()

	// Serve known routes.
	// Using WithRecover function to use if there internal server errors. Inluded in helpers/functions.go

	// Only here is needed to call WithAPIHealtCheck function to check if API is up and running.
	mux.HandleFunc("/index", helpers.WithRecover(WithAPIHealthCheck(handlers.IndexHandler)))

	mux.HandleFunc("/toggle-compare", helpers.WithRecover(handlers.ToggleCompareHandler))
	mux.HandleFunc("/clear-compare", helpers.WithRecover(handlers.ClearCompareHandler))
	mux.HandleFunc("/compare", helpers.WithRecover(handlers.ComparePageHandler))
	mux.HandleFunc("/view", helpers.WithRecover(handlers.ViewCarHandler))
	mux.HandleFunc("/remove-filter", helpers.WithRecover(handlers.RemoveFilterHandler))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	// Static files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Final catch-all handler
	// Purpose is to redirect user to /index instead of just " / "
	// When using just " / " user will always be sended to webpage root " / " and possible error would not be shown.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// If request is exactly "/", redirect to "/index"
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/index", http.StatusFound)
			return
		}

		// Check if the path is registered in mux
		_, pattern := mux.Handler(r)
		if pattern == "" {
			// Unknown path → 404
			helpers.RenderErrorPage(w, http.StatusNotFound, "Sorry, page not found!")
			return
		}

		// Delegate to mux for known paths
		mux.ServeHTTP(w, r)
	})
}
