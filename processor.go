package main

import (
        "log"
        "cars/helpers"
)

func ProcessData() {
        // Log a message indicating that the server is now running.
        log.Println(helpers.Bold + helpers.Green + " >>> Server is now running! >>> " + helpers.Reset)

        // Start a loop that reads data from the DataChannel.
        // The loop continues as long as there is data available in the channel.
        for data := range DataChannel {

                // Check if the received data (HTTP status code) is 200 (OK) or 202 (Accepted).
                if data == 200 || data == 202 {

                        log.Println(helpers.Green + "HTTP Status: " + helpers.Reset, data)

                } else if data >= 400 { // Check if the received data is 400 or greater, indicating an error.

                        log.Println(helpers.Red + "HTTP Status: " + helpers.Reset, data)

                } else {

                        // If the status code is neither a success code (200, 202) nor an error code (>= 400),
                        // log it with yellow styling, indicating a potentially informational or other status.
                        log.Println(helpers.Yellow + "HTTP Status: " + helpers.Reset, data)

                }
        }
}