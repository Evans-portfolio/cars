package helpers

import (
	"fmt"
	"os"
	"time"
	"log"
	"net/http"
	"text/template" // Import text/template for parsing and executing HTML templates.
)


// For printing in terminal some instructions.
func DisplayHelp(){
	fmt.Println(Bold + Blue + "\nAvailable flags: ( " + Reset + "go run *.go -FLAG" + Bold + Blue + " )" + Reset)
	fmt.Println("\n -help (shows this help) \n -readme (shows readme file)")
	fmt.Println("\n------------------------------------------------------------")
	fmt.Println(Bold + Blue + "\nHere is quick instructions to start server:" + Reset)
	fmt.Println("\n - Type \" " + Bold + Green + "go run *.go" + Reset + " \" to start server at default port.")
	fmt.Println(" - If you wish to use custom port, use this command to specify port \" " + Bold + Green + "go run *.go -port=YOUR_PORT " + Reset + "\"")
	fmt.Println(" - Type in your web-browser:  " + Bold + Green + "http://localhost:8080" + Reset + " (remember to change port number if you used custom port).")
	fmt.Print("\n")
}



// ############# Help file

// DisplayHelp reads and displays help information from the "readme.md" file.
func DisplayReadme() {
	// Define the path to the help file
	const readmeFilePath = "readme.md"

	// Attempt to read the help file
	readmeFile, err := os.ReadFile(readmeFilePath)
	if err != nil {
		// Handle specific types of errors
		if os.IsNotExist(err) {
			PrintError(fmt.Sprintf("The help file '%s' does not exist. Please ensure the file is present in the specified directory.", readmeFilePath))
		} else if os.IsPermission(err) {
			PrintError(fmt.Sprintf("Permission denied while trying to read the file '%s'. Please check the file permissions.", readmeFilePath))
		} else {
			PrintError(fmt.Sprintf("An unexpected error occurred while reading the file '%s': %v", readmeFilePath, err))
		}
		return
	}

	// Attempt to display the help information
	fmt.Println("Help Information: ")
	fmt.Println("\n" + string(readmeFile))
}

// PrintError is a helper function to print error messages consistently.
func PrintError(message string) {
	fmt.Println("[ERROR]:", message)
}


func LoadingSpinner() {
	// Define the spinner characters
	spinner := []string{"|", "/", "-", "\\"}

	// Simulate loading for a specific duration
	for i := 0; i < 20; i++ { // Loop 20 times (about 2 seconds at 50ms per frame)
		fmt.Printf("\rLoading... %s ", spinner[i%len(spinner)]) // Print spinner frame
		time.Sleep(50 * time.Millisecond)                      // Pause for 50ms
	}
	fmt.Printf("\r            \n") // Clear spinner and print final message
}



// Function to handle errors and render the error.html page.
func RenderErrorPage(w http.ResponseWriter, statusCode int, errorMsg string) {

	// Set the HTTP status code in the response writer.
	w.WriteHeader(statusCode)

	// Map the status code to a human-readable status text.
	// If the status code is not recognized, use "Unknown Error".
	statusText := http.StatusText(statusCode)
	if statusText == "" {
			statusText = "Unknown Error"
	}

	// Fill the PageData struct with error information to be passed to the template.
	data := PageData{
			Title:      DefaultPageData.Title,    // Use default title.
			Message:    DefaultPageData.Message,  // Use default message.
			StatusCode: statusCode,
			ErrorMsg:   errorMsg,                // Store the custom error message.
	}

	// Load and parse the error.html template file.
	tmpl, err := template.ParseFiles("static/error.html")
	if err != nil {

			// If there's an error loading the template, log it and send a generic 500 error.
			log.Println("Error loading template:", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
	}

	// Execute the template, applying the data to the template and writing the result to the response writer.
	if err := tmpl.Execute(w, data); err != nil {
		
			// If there's an error executing the template, log it and send a generic 500 error.
			log.Println("Error executing template:", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// WithRecover is a middleware that recovers from panics in HTTP handlers
// and renders a user-friendly error page instead of crashing the server.
func WithRecover(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Defer a function to handle any panic that might occur in the handler
		defer func() {
			if err := recover(); err != nil {
				// If a panic is caught, respond with a 404 error page
				// You could use StatusInternalServerError if the issue is truly server-side
				RenderErrorPage(w, http.StatusInternalServerError, "Internal server error. Please contact admins!")
			}
		}()

		// Call the original handler
		handler(w, r)
	}
}