package main

import (
	"cars/helpers"
	"cars/handlers"
	"fmt"
	"log"
)

// ProcessData listens on three global channels and logs or exits based on the type of data.
func ProcessData() {

	for status := range handlers.HandlerStatusChannel {
		if status != "" {
			fmt.Print(helpers.Yellow)
			log.Println(status)
			fmt.Print(helpers.Reset)
		}
	}


	// Handle errors from any server
	for err := range errorsChannel {
		if err != nil {
			fmt.Println(helpers.Red + "ERROR > ")
			log.Println(err)
			fmt.Println(helpers.Reset)
			return
		}
	}
/*
	if handlers.HandlerErrorChannel != nil {
		httpStatusPrinter(handlers.HandlerErrorChannel)
	}
	if HttpStatusChannel != nil {
		httpStatusPrinter(HttpStatusChannel)
	}
*/



}

/*
func httpStatusPrinter(rangeData chan int) {
	// Start a loop that reads data from the DataChannel.
	// The loop continues as long as there is data available in the channel.
	for data := range rangeData {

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
}*/