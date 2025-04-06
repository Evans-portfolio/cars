package helpers

import (
	"fmt"
	"os"
	"time"
)

// ############# Help file

// DisplayHelp reads and displays help information from the "readme.md" file.
func DisplayHelp() {
	// Define the path to the help file
	const readmeFilePath = "../readme.md"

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