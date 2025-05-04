package main

import (
	"cars/helpers"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"path/filepath"
	"sync"
	"time"
)

var (

	// Channel for reporting server errors
	errorsChannel = make(chan error)

	// Variable to check if API server is started.
	ApiAvailable = true

	// Holds the process of the external API server
	cmd *exec.Cmd
)

func main() {
	// CLI flags
	readmeInfo := flag.Bool("readme", false, "Show readme file")
	help := flag.Bool("help", false, "Show quick help")
	port := flag.String("port", "8080", "Port to run HTTP server on")

	// Parse CLI arguments
	flag.Parse()

	// Display help text or README if flags are passed
	if *help {
		helpers.DisplayHelp()
		return
	}
	if *readmeInfo {
		helpers.DisplayReadme()
		return
	}

	// Register HTTP handlers (routes)
	Routes()

	// Start background goroutine for processing status and error channels
	go ProcessData()

	// Show animated loading spinner while servers are starting
	helpers.LoadingSpinner()

	// WaitGroup to track the lifetime of HTTP and API server goroutines
	var wg sync.WaitGroup
	wg.Add(2)

	// Start both servers concurrently
	fmt.Println(helpers.Green + "------------------------------------------------------------------------------------" + helpers.Reset)
	go startHTTPServer(*port, &wg)
	go startAPIServer(&wg)

	// Handle OS-level interrupts like CTRL+C
	HandleShutdown()

	// Wait for both servers to shut down
	wg.Wait()

	// Final log message after shutdown
	fmt.Print(helpers.Green)
	log.Println("All servers stopped. Exiting.")
	fmt.Println(helpers.Green + "------------------------------------------------------------------------------------" + helpers.Reset)
}

// startHTTPServer starts the main HTTP server and listens for errors or shutdown signals.
func startHTTPServer(port string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Print(helpers.Reset + helpers.Yellow)
	log.Println(">> Initializing HTTP server")
	fmt.Print(helpers.Reset)

	// Create HTTP server instance
	server := &http.Server{Addr: ":" + port}

	// Start the HTTP server in a separate goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errorsChannel <- err // Send errors to central error handler
		}
	}()

	// Log startup success
	fmt.Print(helpers.BrightGreen + helpers.Bold)
	log.Println(">> HTTP server is now STARTED!")
	fmt.Print(helpers.Reset)

	// Wait for shutdown signal
	<-errorsChannel

	// Begin graceful shutdown
	fmt.Print(helpers.Yellow)
	log.Println("Shutting down HTTP server...")
	fmt.Print(helpers.Reset)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown server with timeout context
	if err := server.Shutdown(ctx); err != nil {
		fmt.Print(helpers.Red)
		log.Fatal("HTTP server shutdown failed:", err)
		fmt.Print(helpers.Reset)
	}

	// Confirm shutdown success
	fmt.Print(helpers.Green)
	log.Println("HTTP server gracefully stopped.")
	fmt.Print(helpers.Reset)
}

// startAPIServer starts an external API server via a Makefile using `make run`.
func startAPIServer(wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Print(helpers.Reset + helpers.Yellow)
	log.Println(">> Initializing API server")
	fmt.Print(helpers.Reset)

	// Path to API Makefile
	makeDir := filepath.Join(".", "api")
	makefilePath := filepath.Join(makeDir, "Makefile")

	// Ensure Makefile exists
	if _, err := os.Stat(makefilePath); os.IsNotExist(err) {
		ApiAvailable = false
		errorsChannel <- err
		return
	}

	// Build the external command
	cmd = exec.Command("make", "run")
	cmd.Dir = makeDir

	// Optional: Uncomment to stream output to terminal
	// cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr

	// Start the external API server
	if err := cmd.Start(); err != nil {
		ApiAvailable = false
		errorsChannel <- err
		return
	}

	// Log success
	fmt.Print(helpers.BrightGreen + helpers.Bold)
	log.Println(">> API server is now STARTED!")
	fmt.Print(helpers.Reset)

	/* 
	Wait for API process to exit (blocking)
	
	Why the API server exits with signal: terminated ?
	This is a normal way to stop a subprocess, but:
		- Go doesn’t gracefully shut down the API process like it does with http.Server.Shutdown(ctx).
		- The subprocess (your make run command) must handle SIGTERM on its own. If it doesn’t trap the signal and exit cleanly, Go just sees it as “exited due to signal”, which it prints as signal: terminated.
		- Because the API is third party program, we leave it as it.
	*/
	if err := cmd.Wait(); err != nil {
		ApiAvailable = false
		fmt.Print(helpers.Red)
		log.Println("API server exited with error:", err)
		fmt.Print(helpers.Reset)
	}
}

// handleShutdown watches for OS interrupt signals and gracefully stops servers.
func HandleShutdown() {
	sigs := make(chan os.Signal, 1)

	// Watch for SIGINT (CTRL+C) or SIGTERM
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigs

		fmt.Print(helpers.Red + "\n\n")
		log.Println(">>> Received shutdown signal. Stopping servers... >>>")
		fmt.Print("\n" + helpers.Reset)

		// Attempt to stop the API server
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Signal(syscall.SIGTERM)
		}

		// Notify HTTP server to shutdown
		close(errorsChannel)
	}()
	
}

// WithAPIHealthCheck wraps handlers to return HTTP 500 if the API server is unavailable.
func WithAPIHealthCheck(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !ApiAvailable {
			helpers.RenderErrorPage(w, http.StatusInternalServerError, "API server is currently unavailable.")
			return
		}
		handler(w, r)
	}
}