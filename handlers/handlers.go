package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
	"sort"
	"encoding/base64"
	"cars/helpers"
)

	// Overall program status channel for logging and diagnostics
	var HandlerStatusChannel = make(chan string)
	var HandlerErrorChannel = make(chan int)

	var errorMsg string // Variable to store error messages.

// API endpoints for fetching car-related data
const (
	API_BASE_URL           = "http://localhost:3000/api"
	CARS_ENDPOINT          = "/models"
	MANUFACTURERS_ENDPOINT = "/manufacturers"
	CATEGORIES_ENDPOINT    = "/categories"
	IMAGES_ENDPOINT        = "/images"
)

// CarModels represents the structure of a car model from the API
// Includes basic info and nested specifications
type CarModels struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ManufacturerID int    `json:"manufacturerId"`
	CategoryID     int    `json:"categoryId"`
	Year           int    `json:"year"`
	Specifications struct {
		Engine       string `json:"engine"`
		Horsepower   int    `json:"horsepower"`
		Transmission string `json:"transmission"`
		Drivetrain   string `json:"drivetrain"`
	} `json:"specifications"`
	Image string `json:"image"`
}

// Manufacturer represents a car manufacturer from the API
// Used to show human-readable names
type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

// Category represents a vehicle category/type from the API
// E.g., SUV, Sedan, Truck, etc.
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}


// ExtendedCarModel enriches CarModels with display data
// Adds human-readable manufacturer and category
// Tracks if selected for comparison
// Builds image URL for easy template rendering
type ExtendedCarModel struct {
	CarModels
	ManufacturerName string
	CategoryName     string
	IsSelected       bool
	ImageURL         string
}

// Generic fetchData function for any data type from API
func fetchData[T any](endpoint string) ([]T, error) {
	resp, err := http.Get(API_BASE_URL + endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data []T
	err = json.NewDecoder(resp.Body).Decode(&data)
	return data, err
}

// getUniqueYears extracts and sorts unique years from a slice of CarModels
func getUniqueYears(cars []CarModels) []int {
	uniqueYears := make(map[int]bool)
	for _, car := range cars {
		uniqueYears[car.Year] = true
	}

	years := make([]int, 0, len(uniqueYears))
	for year := range uniqueYears {
		years = append(years, year)
	}
	sort.Ints(years)
	return years
}

// enrichCar enhances a CarModel with names and image URLs
func enrichCar(car CarModels, manufacturers []Manufacturer, categories []Category, selected map[int]ExtendedCarModel) ExtendedCarModel {
	enhanced := ExtendedCarModel{
		CarModels: car,
		ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image),
	}

	// Look up manufacturer name
	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			enhanced.ManufacturerName = m.Name
			break
		}
	}

	// Look up category name
	for _, c := range categories {
		if c.ID == car.CategoryID {
			enhanced.CategoryName = c.Name
			break
		}
	}

	// Mark as selected for comparison if present
	_, enhanced.IsSelected = selected[car.ID]
	return enhanced
}

// extractFilters parses query params cleanly from the request
func extractFilters(r *http.Request) (search, manu, cat, year, trans, drive, view string) {
	q := r.URL.Query()
	search = q.Get("search")
	manu = q.Get("manufacturer")
	cat = q.Get("category")
	year = q.Get("year")
	trans = q.Get("transmission")
	drive = q.Get("drivetrain")
	view = q.Get("view")
	if view == "" {
		view = "grid" // Default to grid view
	}
	return
}

// filterCars applies all user-selected filters
func filterCars(cars []ExtendedCarModel, search, manu, cat, year, trans, drive string) []ExtendedCarModel {
	filtered := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		if search != "" && !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) {
			continue
		}
		if manu != "" && !strings.EqualFold(strconv.Itoa(car.ManufacturerID), manu) {
			continue
		}
		if cat != "" && !strings.EqualFold(strconv.Itoa(car.CategoryID), cat) {
			continue
		}
		if year != "" && !strings.EqualFold(strconv.Itoa(car.Year), year) {
			continue
		}
		if trans != "" && !strings.EqualFold(car.Specifications.Transmission, trans) {
			continue
		}
		if drive != "" && !strings.EqualFold(car.Specifications.Drivetrain, drive) {
			continue
		}
		filtered = append(filtered, car)
	}
	return filtered
}

func getSelectedCarsFromCookie(r *http.Request) (map[int]ExtendedCarModel, error) {
	cookie, err := r.Cookie("compare")
	if err != nil {
		return make(map[int]ExtendedCarModel), nil
	}

	// Decode from base64
	decoded, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		return make(map[int]ExtendedCarModel), nil
	}

	var cars map[int]ExtendedCarModel
	err = json.Unmarshal(decoded, &cars)
	if err != nil {
		return make(map[int]ExtendedCarModel), nil
	}

	return cars, nil
}

// saveSelectedCarsToCookie stores the selected cars in a cookie
func saveSelectedCarsToCookie(w http.ResponseWriter, cars map[int]ExtendedCarModel) error {
	data, err := json.Marshal(cars)
	if err != nil {
		return err
	}

	// Base64 encode the JSON
	encoded := base64.StdEncoding.EncodeToString(data)

	http.SetCookie(w, &http.Cookie{
		Name:    "compare",
		Value:   encoded,
		Expires: time.Now().Add(24 * time.Hour),
		Path:    "/",
	})
	HandlerStatusChannel <- "Cookie set!"
	return nil
}

// IndexHandler handles the homepage
// Shows all filtered cars, view toggle, and comparison bar
func IndexHandler(w http.ResponseWriter, r *http.Request) {

	cars, err := fetchData[CarModels](CARS_ENDPOINT)
	if err != nil {
		errorMsg = "Failed to load car models"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car models loaded from API!"

	manufacturers, err := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT)
	if err != nil {
		errorMsg = "Failed to load car manufacturers"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car manufacturers loaded from API!"

	categories, err := fetchData[Category](CATEGORIES_ENDPOINT)
	if err != nil {
		errorMsg = "Failed to load car types"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Car types loaded from API!"

	selectedCars, err := getSelectedCarsFromCookie(r)
	if err != nil {
		errorMsg = "Failed to load selected cars"
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	HandlerStatusChannel <- "Selected cars loaded!"

	uniqueYears := getUniqueYears(cars) // Get the unique years

	search, manu, cat, year, trans, drive, view := extractFilters(r)

	enhancedCars := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		enhancedCars = append(enhancedCars, enrichCar(car, manufacturers, categories, selectedCars))
	}

	filteredCars := filterCars(enhancedCars, search, manu, cat, year, trans, drive)

	tmpl := template.Must(template.ParseFiles("static/index.html"))
	data := map[string]interface{}{
		"Cars":          filteredCars,
		"Manufacturers": manufacturers,
		"Categories":    categories,
		"SelectedCars":  selectedCars,
		"ViewMode":      view,
		"Search":        search,
		"Years":         uniqueYears,
	}
	tmpl.Execute(w, data)
}

func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	carID, _ := strconv.Atoi(r.FormValue("id"))
	action := r.FormValue("action")


	msg := fmt.Sprintf("ToggleCompareHandler: carID = %d, action = %s", carID, action)
	HandlerStatusChannel <- msg

	selectedCars, _ := getSelectedCarsFromCookie(r)

	msg = fmt.Sprintf("Before toggle, selected: %v", selectedCars)
	HandlerStatusChannel <- msg

	if _, exists := selectedCars[carID]; exists {
		delete(selectedCars, carID)
	} else if action == "add" {
		if len(selectedCars) >= 3 {
			errorMsg = "Can only compare up to 3 cars"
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

	saveSelectedCarsToCookie(w, selectedCars)

	msg = fmt.Sprintf("After toggle, selected %v", selectedCars)
	HandlerStatusChannel <- msg

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ViewCarHandler shows a single car's detail (currently unused)
func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
	carID, _ := strconv.Atoi(r.URL.Query().Get("id"))
	cars, _ := fetchData[CarModels](CARS_ENDPOINT)
	manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT)
	categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)
	selectedCars, _ := getSelectedCarsFromCookie(r)

	var foundCar ExtendedCarModel
	for _, car := range cars {
		if car.ID == carID {
			foundCar = enrichCar(car, manufacturers, categories, selectedCars)
			break
		}
	}

	if foundCar.ID == 0 {
		errorMsg = "Not found"
		helpers.RenderErrorPage(w, http.StatusNotFound, errorMsg)
		HandlerErrorChannel <- http.StatusNotFound
		return
	}

	tmpl := template.Must(template.ParseFiles("static/index.html"))
	tmpl.Execute(w, foundCar)
}

func ClearCompareHandler(w http.ResponseWriter, r *http.Request) {

	saveSelectedCarsToCookie(w, make(map[int]ExtendedCarModel)) // Empty the cookie

	msg := "Comparison list cleared"
	HandlerStatusChannel <- msg

	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

func ComparePageHandler(w http.ResponseWriter, r *http.Request) {
	selectedCars, err := getSelectedCarsFromCookie(r)
	if err != nil {
		errorMsg = fmt.Sprintf("Error reading cookie: %v", err)
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerStatusChannel <- errorMsg
	}

	msg := fmt.Sprintf("After toggle, selected %v", len(selectedCars))
	HandlerStatusChannel <- msg

	if len(selectedCars) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	cars := make([]ExtendedCarModel, 0, len(selectedCars))
	for _, car := range selectedCars {
		cars = append(cars, car)
	}

	tmpl := template.Must(template.ParseFiles("static/compare.html"))
	data := map[string]interface{}{
		"Cars": cars,
	}
	tmpl.Execute(w, data)
}