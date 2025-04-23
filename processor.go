package main

import (
	"cars/helpers"
	"cars/handlers"
	"fmt"
	"log"
)

// ProcessData listens on three global channels and logs or exits based on the type of data.
func ProcessData() {

	// Printing messages from handlers.go file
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
}