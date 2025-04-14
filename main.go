package main

import (
	//"bytes"
	"cars/handlers"
	"cars/helpers"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"path/filepath"
	"context"

)

// HttpStatusChannel is a channel of type int, used to send HTTP status codes between goroutines.
// It's used here to signal successful HTTP requests after processing.
var HttpStatusChannel = make(chan int)

var cmd *exec.Cmd // Global variable to hold the API server process
	// Initialize channels for error handling
var	errorsChannel = make(chan error)
var	succesChannel = make(chan string)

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

		// Start a goroutine to process data from the DataChannel.
		go ProcessData()

		helpers.LoadingSpinner()



	var wg sync.WaitGroup
	wg.Add(2) // We are starting 2 servers

	// Starting the HTTP server
	go func() {
		defer wg.Done()

		// Log a message indicating that the HTTP server is starting
		fmt.Print(helpers.Yellow)
		log.Println(">> initializing HTTP server")
		fmt.Print(helpers.Reset)

		// Setup HTTP server with the ability to listen on a specific port
		port := flag.String("port", "8080", "Default port will be 8080")
		flag.Parse()

		// Start HTTP server
		server := &http.Server{Addr: ":" + *port, Handler: nil}

		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errorsChannel <- err
			}
		}()

		fmt.Print(helpers.BrightGreen + helpers.Bold)
		log.Println(">> HTTP server is now STARTED!")
		fmt.Print(helpers.Reset)


		// Wait for termination signal to shutdown the HTTP server
		<-errorsChannel

		fmt.Print(helpers.Yellow)
		log.Println("Shutting down HTTP server...")
		fmt.Print(helpers.Reset)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			fmt.Print(helpers.Red)
			log.Fatal("HTTP server shutdown failed:", err)
			fmt.Print(helpers.Reset)
		}
		fmt.Print(helpers.Green)
		log.Println("HTTP server gracefully stopped.")
		fmt.Print(helpers.Reset)
	}()

	// Starting the API resource server
	go func() {
		defer wg.Done()

		// Log a message indicating that the API server is starting
		fmt.Print(helpers.Yellow)
		log.Println(">> initializing API server")
		fmt.Print(helpers.Reset)

		// Define the Makefile path
		makeDir := filepath.Join(".", "api")
		makefilePath := filepath.Join(makeDir, "Makefile")

		// Check if Makefile exists
		if _, err := os.Stat(makefilePath); os.IsNotExist(err) {
			errorsChannel <- err
			return
		}

		// Run the Makefile with `make run`
		cmd = exec.Command("make", "run")
		cmd.Dir = makeDir

		// This prints API makefile output, uncomment if you want to see it.
		//cmd.Stdout = os.Stdout
		//cmd.Stderr = os.Stderr

		// Start the API server
		if err := cmd.Start(); err != nil {
			log.Println(">>> API server failed to start >>>")
			errorsChannel <- err
			return
		}

		fmt.Print(helpers.BrightGreen + helpers.Bold)
		log.Println(">> API server is now STARTED!")
		fmt.Print(helpers.Reset)

		// Wait for the API server to finish
		if err := cmd.Wait(); err != nil {
			fmt.Print(helpers.Red)
			log.Println("API server exited with error:", err)
			fmt.Print(helpers.Reset)
		}
	}()

	// Handle OS signals (e.g., CTRL+C)
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigs

		fmt.Print(helpers.Red)
		log.Print("\n\n >>> Received CTRL+C. Stopping servers... >>>\n\n")
		fmt.Print(helpers.Reset)

		// Try to stop the API server (if running)
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}

		// Close the error channel to notify the servers to shut down
		close(errorsChannel)
	}()

	// Wait for both servers to complete
	wg.Wait()
	fmt.Print(helpers.Green)
	log.Println("All servers stopped. Exiting.\n")
	fmt.Print(helpers.Reset)
	}
}
