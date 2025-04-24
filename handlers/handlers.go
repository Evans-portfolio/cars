package handlers

import (
	"cars/helpers"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Overall program status channel for logging and diagnostics
var HandlerStatusChannel = make(chan string)
var HandlerErrorChannel = make(chan int)

var errorMsg string // Variable to store error messages.

// API endpoints for fetching car-related data
const (
	API_BASE_URL           = "http://localhost:3000/api" // Base URL of the external API.
	CARS_ENDPOINT          = "/models"                   // Endpoint for fetching car models.
	MANUFACTURERS_ENDPOINT = "/manufacturers"            // Endpoint for fetching car manufacturers.
	CATEGORIES_ENDPOINT    = "/categories"               // Endpoint for fetching car categories.
	IMAGES_ENDPOINT        = "/images"                   // Endpoint for fetching car images.
)

// CarModels represents the structure of a car model from the API
// Includes basic info and nested specifications
type CarModels struct {
	ID             int      `json:"id"`             // Unique identifier for the car model.
	Name           string   `json:"name"`           // Name of the car model.
	ManufacturerID int      `json:"manufacturerId"` // Foreign key linking to the Manufacturer.ID.
	CategoryID     int      `json:"categoryId"`     // Foreign key linking to the Category.ID.
	Year           int      `json:"year"`           // Manufacturing year of the car model.
	Specifications struct { // Nested struct to hold car specifications.
		Engine       string `json:"engine"`       // Engine type of the car.
		Horsepower   int    `json:"horsepower"`   // Horsepower of the car's engine.
		Transmission string `json:"transmission"` // Transmission type (e.g., Automatic, Manual).
		Drivetrain   string `json:"drivetrain"`   // Drivetrain type (e.g., FWD, RWD, AWD).
	} `json:"specifications"`
	Image string `json:"image"` // Filename or path to the car's image.
}

// Manufacturer represents a car manufacturer from the API
// Used to show human-readable names
type Manufacturer struct {
	ID           int    `json:"id"`           // Unique identifier for the manufacturer.
	Name         string `json:"name"`         // Name of the car manufacturer.
	Country      string `json:"country"`      // Country where the manufacturer is based.
	FoundingYear int    `json:"foundingYear"` // Year the manufacturer was founded.
}

// Category represents a vehicle category/type from the API
// E.g., SUV, Sedan, Truck, etc.
type Category struct {
	ID   int    `json:"id"`   // Unique identifier for the category.
	Name string `json:"name"` // Name of the car category.
}

// ExtendedCarModel enriches CarModels with display data
// Adds human-readable manufacturer and category
// Tracks if selected for comparison
// Builds image URL for easy template rendering
type ExtendedCarModel struct {
	CarModels               // Embeds the CarModels struct.
	ManufacturerName string // Human-readable name of the manufacturer.
	CategoryName     string // Human-readable name of the category.
	IsSelected       bool   // Flag indicating if the car is selected for comparison.
	ImageURL         string // Full URL to the car's image.
	Country			 string // Manufacturers origin country.
	FoundingYear	 int	// Manufacturers founding year.
}

// Generic fetchData function for any data type from API
func fetchData[T any](endpoint string) ([]T, error) {
	resp, err := http.Get(API_BASE_URL + endpoint) // Make a GET request to the specified API endpoint.
	if err != nil {                                // Check for errors during the HTTP request.
		return nil, err
	}
	defer resp.Body.Close() // Ensure the response body is closed after the function returns.

	var data []T                                   // Declare a slice of the generic type T to hold the API response.
	err = json.NewDecoder(resp.Body).Decode(&data) // Decode the JSON response from the body into the data slice.
	return data, err                               // Return the populated data slice and any decoding error.
}

// getUniqueYears extracts and sorts unique years from a slice of CarModels
func getUniqueYears(cars []CarModels) []int {
	uniqueYears := make(map[int]bool) // Create a map to store unique years as keys (boolean value doesn't matter here).
	for _, car := range cars {        // Iterate over each car model.
		uniqueYears[car.Year] = true // Add the car's year to the map (duplicates will be overwritten).
	}

	years := make([]int, 0, len(uniqueYears)) // Create a slice to store the unique years with an initial capacity.
	for year := range uniqueYears {           // Iterate over the keys (unique years) in the map.
		years = append(years, year) // Append each unique year to the years slice.
	}
	sort.Ints(years) // Sort the years slice in ascending order.
	return years
}

// enrichCar enhances a CarModel with names and image URLs
func enrichCar(car CarModels, manufacturers []Manufacturer, categories []Category, selected map[int]ExtendedCarModel) ExtendedCarModel {
	enhanced := ExtendedCarModel{ // Create a new ExtendedCarModel instance.
		CarModels: car,                                                              // Embed the original CarModels data.
		ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image), // Construct the full image URL.
	}

	// Look up manufacturer name
	for _, m := range manufacturers { // Iterate over the list of manufacturers.
		if m.ID == car.ManufacturerID { // Check if the manufacturer's ID matches the car's ManufacturerID.
			enhanced.ManufacturerName = m.Name		// Assign the manufacturer's name to the enhanced car model.
			enhanced.Country = m.Country			// Assing the manufacturer's country to the enhanced car model.
			enhanced.FoundingYear = m.FoundingYear	// Assing the manufacturer's founding year to the enhanced car model.
			break                              // Exit the loop once a match is found.
		}
	}

	// Look up category name
	for _, c := range categories { // Iterate over the list of categories.
		if c.ID == car.CategoryID { // Check if the category's ID matches the car's CategoryID.
			enhanced.CategoryName = c.Name // Assign the category's name to the enhanced car model.
			break                          // Exit the loop once a match is found.
		}
	}

	// Mark as selected for comparison if present
	_, enhanced.IsSelected = selected[car.ID] // Check if the car's ID exists in the selected cars map and update IsSelected.
	return enhanced                           // Return the enriched car model.
}

// extractFilters parses query params cleanly from the request
func extractFilters(r *http.Request) (search, manu, cat, year, trans, drive, view string) {
	q := r.URL.Query()
	search = q.Get("search")
	manu = q.Get("manufacturer")
	year = q.Get("year")
	trans = q.Get("transmission")
	drive = q.Get("drivetrain")
	view = q.Get("view")
	if view == "" {               // If the 'view' parameter is empty.
		view = "grid" // Default the view to "grid".
	}
	return // Return all the extracted filter values.
}

// filterCars applies all user-selected filters
func filterCars(cars []ExtendedCarModel, search, manu, cat, year, trans, drive string) []ExtendedCarModel {

	filtered := make([]ExtendedCarModel, 0, len(cars)) // Create a new slice to hold the filtered cars with an initial capacity.

	for _, car := range cars {                         // Iterate over each extended car model.
		if search != "" && !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) { // Check if a search term is provided and if the car name (case-insensitive) does not contain it.
			continue // Skip to the next car if it doesn't match the search criteria.
		}
		if manu != "" && !strings.EqualFold(strconv.Itoa(car.ManufacturerID), manu) { // Check if a manufacturer filter is provided and if the car's ManufacturerID (converted to string) is not equal (case-insensitive) to the filter.
			continue
		}
		if cat != "" && !strings.EqualFold(strconv.Itoa(car.CategoryID), cat) { // Check if a category filter is provided and if the car's CategoryID (converted to string) is not equal (case-insensitive) to the filter.
			continue
		}
		if year != "" && !strings.EqualFold(strconv.Itoa(car.Year), year) { // Check if a year filter is provided and if the car's Year (converted to string) is not equal (case-insensitive) to the filter.
			continue
		}
		if trans != "" && !strings.EqualFold(car.Specifications.Transmission, trans) { // Check if a transmission filter is provided and if the car's Transmission is not equal (case-insensitive) to the filter.
			continue
		}
		if drive != "" && !strings.EqualFold(car.Specifications.Drivetrain, drive) { // Check if a drivetrain filter is provided and if the car's Drivetrain is not equal (case-insensitive) to the filter.
			continue
		}
		filtered = append(filtered, car) // If the car passes all filters, append it to the filtered slice.
	}
	return filtered
}

func getSelectedCarsFromCookie(r *http.Request) (map[int]ExtendedCarModel, error) {
	cookie, err := r.Cookie("compare") // Try to get the "compare" cookie from the request.
	if err != nil {                    // If the cookie is not found or there's an error.
		return make(map[int]ExtendedCarModel), nil // Return an empty map and a nil error (cookie might not exist yet).
	}

	// Decode from base64
	decoded, err := base64.StdEncoding.DecodeString(cookie.Value) // Decode the base64 encoded cookie value.
	if err != nil {                                               // If there's an error during base64 decoding.
		return make(map[int]ExtendedCarModel), nil // Return an empty map and a nil error (cookie value might be corrupted).
	}

	var cars map[int]ExtendedCarModel    // Declare a map to store the selected cars.
	err = json.Unmarshal(decoded, &cars) // Unmarshal the JSON data from the decoded cookie value into the cars map.
	if err != nil {                      // If there's an error during JSON unmarshaling.
		return make(map[int]ExtendedCarModel), nil // Return an empty map and a nil error (JSON data in cookie might be invalid).
	}

	return cars, nil // Return the map of selected cars and a nil error if everything is successful.
}

// saveSelectedCarsToCookie stores the selected cars in a cookie
func saveSelectedCarsToCookie(w http.ResponseWriter, cars map[int]ExtendedCarModel) error {
	data, err := json.Marshal(cars) // Marshal the selected cars map into JSON data.
	if err != nil {
		return err
	}

	// Base64 encode the JSON
	encoded := base64.StdEncoding.EncodeToString(data) // Base64 encode the JSON data.

	http.SetCookie(w, &http.Cookie{ // Set the "compare" cookie in the HTTP response.
		Name:    "compare",                      // Name of the cookie.
		Value:   encoded,                        // Base64 encoded JSON data as the cookie value.
		Expires: time.Now().Add(24 * time.Hour), // Set the cookie to expire in 24 hours.
		Path:    "/",                            // Make the cookie available for all paths on the domain.
	})
	HandlerStatusChannel <- "Cookie set!" // Send a status message to the handler status channel.
	return nil                            // Return nil to indicate success.
}

// IndexHandler handles the homepage
// Shows all filtered cars, view toggle, and comparison bar
func IndexHandler(w http.ResponseWriter, r *http.Request) {

	cars, err := fetchData[CarModels](CARS_ENDPOINT) // Fetch car models from the API.
	if err != nil {
		errorMsg = "Failed to load car models"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car models loaded from API!"

	manufacturers, err := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT) // Fetch car manufacturers from the API.
	if err != nil {
		errorMsg = "Failed to load car manufacturers"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car manufacturers loaded from API!"

	categories, err := fetchData[Category](CATEGORIES_ENDPOINT) // Fetch car categories from the API.
	if err != nil {
		errorMsg = "Failed to load car types"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car types loaded from API!"

	selectedCars, err := getSelectedCarsFromCookie(r) // Retrieve selected cars from the cookie.
	if err != nil {
		errorMsg = "Failed to load selected cars"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Selected cars loaded!"

	uniqueYears := getUniqueYears(cars)

	search, manu, cat, year, trans, drive, view := extractFilters(r) // Extract filter parameters from the request.

	enhancedCars := make([]ExtendedCarModel, 0, len(cars)) // Create a slice to hold enhanced car models.

	for _, car := range cars {
		enhancedCars = append(enhancedCars, enrichCar(car, manufacturers, categories, selectedCars)) // Enrich each car model with manufacturer and category names, and selection status.
	}

	filteredCars := filterCars(enhancedCars, search, manu, cat, year, trans, drive) // Apply the filters to the enhanced car models.

	tmpl := template.Must(template.ParseFiles("static/index.html"))

	data := map[string]interface{}{ // Create a map to hold the data to be passed to the template.
		"PageData": helpers.PageData{ // Data for the page title and message.
			Title:      "Cars Viewer",
			Message:    "Discover your perfect ride",
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
			ErrorMsg:   "",
		},
		"Cars":          filteredCars,  // The filtered list of extended car models.
		"Manufacturers": manufacturers, // List of car manufacturers.
		"Categories":    categories,    // List of car categories.
		"SelectedCars":  selectedCars,  // Map of cars selected for comparison.
		"ViewMode":      view,          // Current view mode (e.g., "grid", "list").
		"Search":        search,        // Current search term.
		"Years":         uniqueYears,   // List of unique manufacturing years.
	}

	err = tmpl.Execute(w, data) // Execute the template with the provided data and write the result to the response writer.
	if err != nil {
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		return
	}
}
func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	// Read query parameters instead of form data
	carIDStr := r.URL.Query().Get("id")
	action := r.URL.Query().Get("action")

	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusBadRequest, "Invalid car ID")
		HandlerErrorChannel <- http.StatusBadRequest
		return
	}

	msg := fmt.Sprintf("ToggleCompareHandler: carID = %d, action = %s", carID, action)
	HandlerStatusChannel <- msg

	selectedCars, _ := getSelectedCarsFromCookie(r)

	msg = fmt.Sprintf("Before toggle, selected: %v", selectedCars)
	HandlerStatusChannel <- msg

	if _, exists := selectedCars[carID]; exists {
		delete(selectedCars, carID)
	} else if action == "add" {
		if len(selectedCars) >= 7 {
			errorMsg := "Can only compare up to 7 cars"
			helpers.RenderErrorPage(w, http.StatusBadRequest, errorMsg)
			HandlerErrorChannel <- http.StatusBadRequest
			return
		}
		cars, _ := fetchData[CarModels](CARS_ENDPOINT)
		manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT)
		categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)

		for _, car := range cars {
			if car.ID == carID {
				selectedCars[carID] = enrichCar(car, manufacturers, categories, selectedCars)
				break
			}
		}
	}

	// Save the updated selection
	saveSelectedCarsToCookie(w, selectedCars)

	// Redirect back to the referring page or a default view
	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}



/*
func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseForm()                               // Parse the form data from the request.
	carID, _ := strconv.Atoi(r.FormValue("id")) // Get the car ID from the form and convert it to an integer.
	action := r.FormValue("action")             // Get the action ("add" or "remove") from the form.

	msg := fmt.Sprintf("ToggleCompareHandler: carID = %d, action = %s", carID, action)
	HandlerStatusChannel <- msg

	selectedCars, _ := getSelectedCarsFromCookie(r) // Get the currently selected cars from the cookie.

	msg = fmt.Sprintf("Before toggle, selected: %v", selectedCars)
	HandlerStatusChannel <- msg

	if _, exists := selectedCars[carID]; exists { // Check if the car is already in the selected cars map.
		delete(selectedCars, carID) // If it exists, remove it (toggle off).
	} else if action == "add" { // If the car is not selected and the action is "add".
		if len(selectedCars) >= 7 { // Check if the maximum number of cars for comparison (5) has been reached.
			errorMsg = "Can only compare up to 7 cars"
			helpers.RenderErrorPage(w, http.StatusBadRequest, errorMsg)
			HandlerErrorChannel <- http.StatusBadRequest
			return
		}
		cars, _ := fetchData[CarModels](CARS_ENDPOINT)                      // Fetch all car models.
		manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT) // Fetch all manufacturers.
		categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)           // Fetch all categories.

		for _, car := range cars { // Iterate through all fetched car models.
			if car.ID == carID { // Find the car with the ID from the request.
				selectedCars[carID] = enrichCar(car, manufacturers, categories, selectedCars) // Enrich the car and add it to the selected cars map.
				break                                                                         // Exit the loop once the car is found.
			}
		}
	}

	saveSelectedCarsToCookie(w, selectedCars) // Save the updated selected cars map back to the cookie.

	msg = fmt.Sprintf("After toggle, selected %v", selectedCars)
	HandlerStatusChannel <- msg // Send a status message showing the selected cars after the toggle.

	http.Redirect(w, r, "/", http.StatusSeeOther) // Redirect the user back to the homepage.
}*/

// ViewCarHandler shows a single car's detail (currently unused)
/*func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
	carID, _ := strconv.Atoi(r.URL.Query().Get("id"))                   // Get the car ID from the query parameters.
	cars, _ := fetchData[CarModels](CARS_ENDPOINT)                      // Fetch all car models.
	manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT) // Fetch all manufacturers.
	categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)           // Fetch all categories.
	selectedCars, _ := getSelectedCarsFromCookie(r)                     // Get the currently selected cars from the cookie.

	var foundCar ExtendedCarModel // Declare a variable to hold the found car.
	for _, car := range cars {    // Iterate through all fetched car models.
		if car.ID == carID { // Find the car with the requested ID.
			foundCar = enrichCar(car, manufacturers, categories, selectedCars) // Enrich the found car.
			break                                                              // Exit the loop once the car is found.
		}
	}

	if foundCar.ID == 0 { // If no car with the given ID was found.
		errorMsg = "Not found"
		helpers.RenderErrorPage(w, http.StatusNotFound, errorMsg)
		HandlerErrorChannel <- http.StatusNotFound
		return
	}

	tmpl := template.Must(template.ParseFiles("static/index.html")) // Parse the HTML template file (currently using the index template).
	tmpl.Execute(w, foundCar)                                       // Execute the template with the found car data.
}*/


func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
    // Get the car ID from the URL query
    carIDStr := r.URL.Query().Get("id")
    carID, err := strconv.Atoi(carIDStr)
    if err != nil {
        http.Error(w, "Invalid car ID", http.StatusBadRequest)
        return
    }

    // Fetch all cars and find the one with the matching ID
    cars, err := fetchData[CarModels](CARS_ENDPOINT)
    if err != nil {
        http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
        return
    }

    manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT)
    categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)

    var selectedCar ExtendedCarModel
    found := false
    for _, car := range cars {
        if car.ID == carID {
            selectedCar = enrichCar(car, manufacturers, categories, nil)
            found = true
            break
        }
    }

    if !found {
        http.Error(w, "Car not found", http.StatusNotFound)
        return
    }

    tmpl := template.Must(template.ParseFiles("static/car-detail.html"))
    data := map[string]interface{}{
        "Car": selectedCar,
    }

    err = tmpl.Execute(w, data)
    if err != nil {
        http.Error(w, "Failed to render page", http.StatusInternalServerError)
    }
}




func ClearCompareHandler(w http.ResponseWriter, r *http.Request) {

	saveSelectedCarsToCookie(w, make(map[int]ExtendedCarModel)) // Empty the cookie by saving an empty map.

	msg := "Comparison list cleared"
	HandlerStatusChannel <- msg // Send a status message indicating that the comparison list has been cleared.

	referer := r.Header.Get("Referer") // Get the Referer header to redirect back to the previous page.
	if referer == "" {                 // If the Referer header is not present.
		referer = "/" // Redirect to the homepage.
	}
	http.Redirect(w, r, referer, http.StatusSeeOther) // Redirect the user back to the referring page.
}

func ComparePageHandler(w http.ResponseWriter, r *http.Request) {
	selectedCars, err := getSelectedCarsFromCookie(r) // Get the selected cars from the cookie.
	if err != nil {                                   // Handle error if cookie retrieval fails.
		errorMsg = fmt.Sprintf("Error reading cookie: %v", err)
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerStatusChannel <- errorMsg
	}

	msg := fmt.Sprintf("After toggle, selected %v", len(selectedCars))
	HandlerStatusChannel <- msg // Send a status message indicating the number of selected cars.

	if len(selectedCars) == 0 { // If no cars are selected for comparison.
		http.Redirect(w, r, "/", http.StatusSeeOther) // Redirect back to the homepage.
		return
	}

	cars := make([]ExtendedCarModel, 0, len(selectedCars)) // Create a slice to hold the selected car models.
	for _, car := range selectedCars {                     // Iterate over the selected cars map.
		cars = append(cars, car) // Append each selected car to the slice.
	}

	tmpl := template.Must(template.ParseFiles("static/compare.html")) // Parse the compare page HTML template.
	data := map[string]interface{}{                                   // Create a map to hold the data for the template.
		"Cars": cars, // The slice of selected car models.
	}
	tmpl.Execute(w, data) // Execute the template with the selected cars data.
}
