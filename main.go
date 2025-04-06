package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"cars/helpers"
)

// DataChannel is a channel of type int, used to send HTTP status codes between goroutines.
// It's used here to signal successful HTTP requests after processing.
var DataChannel = make(chan int)

func main() {

	readmeInfo := flag.Bool("readme", false, "Show readme file")
	help := flag.Bool("help", false, "Show quick help")

	// Parse all the defined flags
	flag.Parse()

	if *help {
		fmt.Println(helpers.Bold + helpers.Blue + "\nAvailable flags: ( " + helpers.Reset + "go run *.go -FLAG" + helpers.Bold + helpers.Blue + " )" + helpers.Reset)
		fmt.Println("\n -help (shows this help) \n -readme (shows readme file)")
		fmt.Println("\n------------------------------------------------------------")
		fmt.Println(helpers.Bold + helpers.Blue + "\nHere is quick instructions to start server:" + helpers.Reset)
		fmt.Println("\n - Type \" " + helpers.Bold + helpers.Green + "go run *.go" + helpers.Reset + " \" to start server at default port.")
		fmt.Println(" - If you wish to use custom port, use this command to specify port \" " + helpers.Bold + helpers.Green + "go run *.go -port=YOUR_PORT " + helpers.Reset + "\"")
		fmt.Println(" - Type in your web-browser:  " + helpers.Bold + helpers.Green + "http://localhost:8080" + helpers.Reset + " (remember to change port number if you used custom port).")
		fmt.Print("\n")
		return
	}
	// If help flag is set, display help information and exit
	if *readmeInfo {
		//helpers.DisplayHelp()  // Custom function to display help
		return
	} else {

		// Create a new HTTP request multiplexer (ServeMux).
		// This is used to route incoming HTTP requests to the appropriate handler functions.
		mux := http.NewServeMux()

		// Register a handler function for the root path ("/").
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// Parse the "static/index.html" template file.
			// This function loads and parses the HTML template, returning a *template.Template and an error.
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

			// Send the HTTP status code (200 OK) to the DataChannel to signal successful processing.
			//DataChannel <- http.StatusOK
		})

		// Register a handler function for the favicon.ico path.
		// This prevents the browser from making unnecessary requests for the favicon.
		mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
			// Send an HTTP 404 Not Found response.
			http.NotFound(w, r) // Response 404 so that the browser does not make a useless request again
		})

		// Create a FileServer to serve static files from the "static" directory.
		fs := http.FileServer(http.Dir("static"))

		// Register a handler for the "/static/" path, stripping the "/static/" prefix from the URL.
		mux.Handle("/static/", http.StripPrefix("/static/", fs))

		// Log a message indicating that the server is starting.
		log.Println(helpers.Bold + helpers.Red + " >>> Starting backend server... >>> " + helpers.Reset)

		// Display a loading spinner using the helpers.LoadingSpinner function.
		helpers.LoadingSpinner()

		// Start a goroutine to process data from the DataChannel.
		go ProcessData()

		// Start the HTTP server, listening on port 8080.
		// If an error occurs, log the error and exit the program.

		port := flag.String("port", "8080", "Default port will be 8080")
		flag.Parse()

		if err := http.ListenAndServe(":"+*port, mux); err != nil {
			log.Fatal("Server failed to start:", err)
		}
	}
}
