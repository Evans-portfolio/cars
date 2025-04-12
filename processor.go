package main

import (
	"cars/helpers"
	"fmt"
	"log"
)

func ProcessData() {
	errorCount := 0

	for errorData := range errorsChannel {

		if errorData != nil {
			fmt.Print(helpers.Red)
			log.Print(errorData)
			fmt.Println(helpers.Reset)
			errorCount++
		}

	}

	if errorCount == 0 {
		// Log a message indicating that the server is now running.
		log.Println(helpers.Bold + helpers.Green + " >>> Servers are now started! >>> " + helpers.Reset)
		// Add a new line showing the frontend URL
		log.Println(helpers.Bold + helpers.Cyan + " >>> Access frontend: http://localhost:8080 <<< " + helpers.Reset)
	} else {
		log.Println(helpers.Bold + helpers.Red + " <<< Not all the servers were started! <<< " + helpers.Reset)
	}

	// Start a loop that reads data from the DataChannel.
	// The loop continues as long as there is data available in the channel.
	for data := range HttpStatusChannel {

		// Check if the received data (HTTP status code) is 200 (OK) or 202 (Accepted).
		if data == 200 || data == 202 {

			log.Println(helpers.Green+"HTTP Status: "+helpers.Reset, data)

		} else if data >= 400 { // Check if the received data is 400 or greater, indicating an error.

			log.Println(helpers.Red+"HTTP Status: "+helpers.Reset, data)

		} else {

			// If the status code is neither a success code (200, 202) nor an error code (>= 400),
			// log it with yellow styling, indicating a potentially informational or other status.
			log.Println(helpers.Yellow+"HTTP Status: "+helpers.Reset, data)

		}
	}
}
