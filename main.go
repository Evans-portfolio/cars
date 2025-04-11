package main

import (
	"cars/handlers"
	"cars/helpers"
	"flag"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// HttpStatusChannel is a channel of type int, used to send HTTP status codes between goroutines.
// It's used here to signal successful HTTP requests after processing.
var HttpStatusChannel = make(chan int)

// Channel for collecting errors, within an buffer.
var errorsChannel = make(chan error, 2)

func main() {

	readmeInfo := flag.Bool("readme", false, "Show readme file")
	help := flag.Bool("help", false, "Show quick help")

	// Parse all the defined flags
	flag.Parse()

	if *help {
		// Printing insturctions to terminal.
		helpers.DisplayHelp()
		return

	}

	if *readmeInfo {
		// Printing readme file in terminal.
		helpers.DisplayReadme()
		return

	} else {

		// Starting server and handling routes.

		handlers.Routes()

		// Log a message indicating that the server is starting.
		log.Println(helpers.Bold + helpers.Red + " >>> Starting backend server... >>> " + helpers.Reset)

		// Display a loading spinner using the helpers.LoadingSpinner function.
		helpers.LoadingSpinner()

		// Start a goroutine to process data from the DataChannel.
		go ProcessData()

		var wg sync.WaitGroup
		wg.Add(2) // Starting 2 servers

		// Starting first API resource server
		go func() {
			defer wg.Done()

			// Let's find out the Makefile directory relative to the current file
			makeDir := filepath.Join(".", "api") // Changed from "aspi" to "api"

			// Checking that makefile exist.
			makefilePath := filepath.Join(makeDir, "Makefile")
			if _, err := os.Stat(makefilePath); os.IsNotExist(err) {
				//log.Print("Error: ", err)
				errorsChannel <- err
			}

			// Run Makefile
			cmd := exec.Command("make", "run")
			cmd.Dir = makeDir
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				//log.Print("Error: ", err)
				errorsChannel <- err
			}

		}()

		// Starting the webserver
		go func() {
			defer wg.Done()

			// Start the HTTP server, listening on port 8080.

			port := flag.String("port", "8080", "Default port will be 8080")

			flag.Parse()

			// If an error occurs, log the error and exit the program.
			if err := http.ListenAndServe(":"+*port, nil); err != nil {
				//log.Fatal("Server failed to start:", err)
				//log.Print("Error: ", err)
				errorsChannel <- err
			}

		}()

		wg.Wait()
		close(errorsChannel)

	}
}