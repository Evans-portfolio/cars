package handlers
/*
import (
	"cars/helpers"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// API endpoints
const (
	API_BASE_URL         = "http://localhost:3000/api"
	MODELS_ENDPOINT      = "/models"
	MANUFACTURERS_ENDPOINT = "/manufacturers"
	CATEGORIES_ENDPOINT  = "/categories"
	IMAGES_ENDPOINT      = "/images"
)

// CarModels represents the data format of the car models API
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

// ExtendedCarModel adds additional fields for display
type ExtendedCarModel struct {
	CarModels
	ManufacturerName string
	CategoryName     string
	IsSelected       bool
	ImageURL         string
}

// Manufacturer represents the manufacturer data from the API
type Manufacturer struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	FoundingYear int   `json:"foundingYear"`
}

// Category represents the category data from the API
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// PageData represents the data to be passed to the HTML template
type PageData struct {
	helpers.PageData
	Cars              []ExtendedCarModel
	Manufacturers     []Manufacturer
	Categories        []Category
	UniqueYears       []int
	UniqueTransmissions []string
	UniqueDrivetrains []string
	SelectedCars      []ExtendedCarModel
	TotalCars         int
	FilteredCount     int
	
	// Filter values
	SearchQuery        string
	ManufacturerFilter string
	CategoryFilter     string
	YearFilter         string
	TransmissionFilter string
	DrivetrainFilter   string
	
	// View settings
	ViewMode           string
	
	// User preferences (from cookies)
	RecommendedCars    []ExtendedCarModel
	
	// Messages
	ViewedCarID        string
	ViewedCarName      string
	ShowMessage        bool
}

// Session storage for selected cars (for comparison)
var selectedCars = make(map[int]ExtendedCarModel)

// Cached data to avoid repeated API calls
var (
	cachedCars []CarModels
	cachedManufacturers []Manufacturer
	cachedCategories []Category
	lastCacheUpdate time.Time
)

// IndexHandler handles the main page
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		// If path is not root, return 404
		http.NotFound(w, r)
		return
	}

	// Parse the template
	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		log.Println("Template loading error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Get query parameters
	searchQuery := r.URL.Query().Get("search")
	manufacturerFilter := r.URL.Query().Get("manufacturer")
	categoryFilter := r.URL.Query().Get("category")
	yearFilter := r.URL.Query().Get("year")
	transmissionFilter := r.URL.Query().Get("transmission")
	drivetrainFilter := r.URL.Query().Get("drivetrain")
	viewMode := r.URL.Query().Get("view")
	
	// Default view mode is grid
	if viewMode == "" {
		viewMode = "grid"
	}

	// Fetch data from API
	cars, err := fetchCars()
	if err != nil {
		log.Println("Error fetching cars:", err)
		http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
		return
	}

	manufacturers, err := fetchManufacturers()
	if err != nil {
		log.Println("Error fetching manufacturers:", err)
		http.Error(w, "Failed to fetch manufacturer data", http.StatusInternalServerError)
		return
	}

	categories, err := fetchCategories()
	if err != nil {
		log.Println("Error fetching categories:", err)
		http.Error(w, "Failed to fetch category data", http.StatusInternalServerError)
		return
	}

	// Add manufacturer and category names to cars
	enhancedCars := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		enhancedCar := ExtendedCarModel{
			CarModels: car,
			ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image),
		}
		
		// Add manufacturer name
		for _, m := range manufacturers {
			if m.ID == car.ManufacturerID {
				enhancedCar.ManufacturerName = m.Name
				break
			}
		}
		
		// Add category name
		for _, c := range categories {
			if c.ID == car.CategoryID {
				enhancedCar.CategoryName = c.Name
				break
			}
		}
		
		// Check if car is in comparison list
		_, enhancedCar.IsSelected = selectedCars[car.ID]
		
		enhancedCars = append(enhancedCars, enhancedCar)
	}

	// Extract unique years, transmissions, and drivetrains
	yearsMap := make(map[int]bool)
	transmissionsMap := make(map[string]bool)
	drivetrainsMap := make(map[string]bool)

	for _, car := range enhancedCars {
		yearsMap[car.Year] = true
		transmissionsMap[car.Specifications.Transmission] = true
		drivetrainsMap[car.Specifications.Drivetrain] = true
	}

	years := make([]int, 0, len(yearsMap))
	for y := range yearsMap {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))

	transmissions := make([]string, 0, len(transmissionsMap))
	for t := range transmissionsMap {
		transmissions = append(transmissions, t)
	}
	sort.Strings(transmissions)

	drivetrains := make([]string, 0, len(drivetrainsMap))
	for d := range drivetrainsMap {
		drivetrains = append(drivetrains, d)
	}
	sort.Strings(drivetrains)

	// Filter cars based on query parameters
	var filteredCars []ExtendedCarModel
	for _, car := range enhancedCars {
		// Search filter
		if searchQuery != "" {
			searchLower := strings.ToLower(searchQuery)
			carNameLower := strings.ToLower(car.Name)
			manufacturerLower := strings.ToLower(car.ManufacturerName)
			
			if !strings.Contains(carNameLower, searchLower) && !strings.Contains(manufacturerLower, searchLower) {
				continue
			}
		}

		// Manufacturer filter
		if manufacturerFilter != "" {
			manufacturerId, err := strconv.Atoi(manufacturerFilter)
			if err == nil && car.ManufacturerID != manufacturerId {
				continue
			}
		}

		// Category filter
		if categoryFilter != "" {
			categoryId, err := strconv.Atoi(categoryFilter)
			if err == nil && car.CategoryID != categoryId {
				continue
			}
		}

		// Year filter
		if yearFilter != "" {
			yearValue, err := strconv.Atoi(yearFilter)
			if err == nil && car.Year != yearValue {
				continue
			}
		}

		// Transmission filter
		if transmissionFilter != "" && car.Specifications.Transmission != transmissionFilter {
			continue
		}

		// Drivetrain filter
		if drivetrainFilter != "" && car.Specifications.Drivetrain != drivetrainFilter {
			continue
		}

		filteredCars = append(filteredCars, car)
	}

	// Get the list of selected cars for comparison
	var selectedCarsList []ExtendedCarModel
	for _, car := range selectedCars {
		selectedCarsList = append(selectedCarsList, car)
	}

	// Sort selected cars by ID for consistent order
	sort.Slice(selectedCarsList, func(i, j int) bool {
		return selectedCarsList[i].ID < selectedCarsList[j].ID
	})

	// Get user preferences from cookies
	userPreferences := getUserPreferences(r)
	
	// Generate recommendations based on user preferences
	var recommendations []ExtendedCarModel
	if len(userPreferences) > 0 {
		recommendations = generateRecommendations(enhancedCars, userPreferences, filteredCars)
	}

	// Create template data
	data := PageData{
		PageData: helpers.PageData{
			Title:      "Cars Viewer",
			StatusCode: http.StatusOK,
		},
		Cars:              filteredCars,
		Manufacturers:     manufacturers,
		Categories:        categories,
		UniqueYears:       years,
		UniqueTransmissions: transmissions,
		UniqueDrivetrains: drivetrains,
		SelectedCars:      selectedCarsList,
		TotalCars:         len(enhancedCars),
		FilteredCount:     len(filteredCars),
		SearchQuery:       searchQuery,
		ManufacturerFilter: manufacturerFilter,
		CategoryFilter:    categoryFilter,
		YearFilter:        yearFilter,
		TransmissionFilter: transmissionFilter,
		DrivetrainFilter:  drivetrainFilter,
		ViewMode:          viewMode,
		RecommendedCars:   recommendations,
	}
	
	// Handle viewed car message
	viewedCarID := r.URL.Query().Get("viewed_car")
	if viewedCarID != "" {
		data.ViewedCarID = viewedCarID
		data.ShowMessage = true
		
		// Find the car name for the message
		carID, err := strconv.Atoi(viewedCarID)
		if err == nil {
			for _, car := range enhancedCars {
				if car.ID == carID {
					data.ViewedCarName = car.Name
					break
				}
			}
		}
	}

	// Execute the template
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Template execution error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// ToggleCompareHandler handles adding/removing cars from comparison
func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	carIDStr := r.FormValue("car_id")
	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		http.Error(w, "Invalid car ID", http.StatusBadRequest)
		return
	}

	// Check if already in comparison
	_, exists := selectedCars[carID]

	// If not in comparison and trying to add
	if !exists && r.FormValue("action") == "add" {
		// Limit to 3 cars
		if len(selectedCars) >= 3 {
			http.Error(w, "Can only compare up to 3 cars", http.StatusBadRequest)
			return
		}

		// Find the car in cached data
		cars, err := fetchCars()
		if err != nil {
			http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
			return
		}

		manufacturers, err := fetchManufacturers()
		if err != nil {
			http.Error(w, "Failed to fetch manufacturer data", http.StatusInternalServerError)
			return
		}

		categories, err := fetchCategories()
		if err != nil {
			http.Error(w, "Failed to fetch category data", http.StatusInternalServerError)
			return
		}

		for _, car := range cars {
			if car.ID == carID {
				enhanced := ExtendedCarModel{
					CarModels: car,
					ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image),
				}
				
				// Add manufacturer name
				for _, m := range manufacturers {
					if m.ID == car.ManufacturerID {
						enhanced.ManufacturerName = m.Name
						break
					}
				}
				
				// Add category name
				for _, c := range categories {
					if c.ID == car.CategoryID {
						enhanced.CategoryName = c.Name
						break
					}
				}

				enhanced.IsSelected = true
				selectedCars[carID] = enhanced
				break
			}
		}
	} else if exists && r.FormValue("action") == "remove" {
		// Remove from comparison
		delete(selectedCars, carID)
	}

	// Redirect back to referer
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// ClearCompareHandler removes all cars from comparison
func ClearCompareHandler(w http.ResponseWriter, r *http.Request) {
	selectedCars = make(map[int]ExtendedCarModel)
	
	// Redirect back to referer
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// ViewCarHandler handles viewing a specific car and saves it as preference
func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
    carIDStr := r.URL.Query().Get("id")
    carID, err := strconv.Atoi(carIDStr)
    if err != nil {
        http.Error(w, "Invalid car ID", http.StatusBadRequest)
        return
    }

    // Find the car
    cars, err := fetchCars()
    if err != nil {
        http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
        return
    }

    manufacturers, err := fetchManufacturers()
    if err != nil {
        http.Error(w, "Failed to fetch manufacturer data", http.StatusInternalServerError)
        return
    }

    categories, err := fetchCategories()
    if err != nil {
        http.Error(w, "Failed to fetch category data", http.StatusInternalServerError)
        return
    }

    var targetCar ExtendedCarModel
    found := false

    for _, car := range cars {
        if car.ID == carID {
            enhanced := ExtendedCarModel{
                CarModels: car,
                ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image),
            }
            
            // Add manufacturer name
            for _, m := range manufacturers {
                if m.ID == car.ManufacturerID {
                    enhanced.ManufacturerName = m.Name
                    break
                }
            }
            
            // Add category name
            for _, c := range categories {
                if c.ID == car.CategoryID {
                    enhanced.CategoryName = c.Name
                    break
                }
            }

            targetCar = enhanced
            found = true
            break
        }
    }

    if !found {
        http.Error(w, "Car not found", http.StatusNotFound)
        return
    }

    // Save preference
    userPreferences := getUserPreferences(r)
    saveUserPreference(w, userPreferences, targetCar)

    // Redirect to index page with filter set to show this car's manufacturer
    // This will help the user find similar cars
    redirectURL := fmt.Sprintf("/?manufacturer=%d", targetCar.ManufacturerID)
    
    // Add a flash message to show it was added to preferences
    // Using a query parameter that our index handler can check for
    redirectURL = redirectURL + "&viewed_car=" + strconv.Itoa(carID)
    
    http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// Helper function to refresh the cache if needed
func refreshCache() {
	if time.Since(lastCacheUpdate) < 5*time.Minute && len(cachedCars) > 0 {
		return
	}

	var err error

	// Fetch cars
	cachedCars, err = fetchCars()
	if err != nil {
		log.Printf("Error fetching cars: %v", err)
	}

	// Fetch manufacturers
	cachedManufacturers, err = fetchManufacturers()
	if err != nil {
		log.Printf("Error fetching manufacturers: %v", err)
	}

	// Fetch categories
	cachedCategories, err = fetchCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
	}

	lastCacheUpdate = time.Now()
}

// Helper function to fetch cars from API
func fetchCars() ([]CarModels, error) {
	resp, err := http.Get(API_BASE_URL + MODELS_ENDPOINT)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var cars []CarModels
	if err := json.NewDecoder(resp.Body).Decode(&cars); err != nil {
		return nil, err
	}

	return cars, nil
}

// Helper function to fetch manufacturers from API
func fetchManufacturers() ([]Manufacturer, error) {
	resp, err := http.Get(API_BASE_URL + MANUFACTURERS_ENDPOINT)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var manufacturers []Manufacturer
	if err := json.NewDecoder(resp.Body).Decode(&manufacturers); err != nil {
		return nil, err
	}

	return manufacturers, nil
}

// Helper function to fetch categories from API
func fetchCategories() ([]Category, error) {
	resp, err := http.Get(API_BASE_URL + CATEGORIES_ENDPOINT)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var categories []Category
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, err
	}

	return categories, nil
}

// Helper function to get user preferences from cookies
func getUserPreferences(r *http.Request) map[int]bool {
	preferences := make(map[int]bool)
	
	// Check for preference cookie
	cookie, err := r.Cookie("viewed_cars")
	if err != nil {
		return preferences
	}
	
	// Parse cookie value (comma-separated car IDs)
	if cookie.Value != "" {
		carIDs := strings.Split(cookie.Value, ",")
		for _, idStr := range carIDs {
			id, err := strconv.Atoi(idStr)
			if err == nil {
				preferences[id] = true
			}
		}
	}
	
	return preferences
}

// Helper function to save user preference
func saveUserPreference(w http.ResponseWriter, preferences map[int]bool, car ExtendedCarModel) {
	// Add car to preferences
	preferences[car.ID] = true
	
	// Convert preferences to string
	var carIDs []string
	for id := range preferences {
		carIDs = append(carIDs, strconv.Itoa(id))
	}
	
	// Keep only 10 most recent preferences
	if len(carIDs) > 10 {
		carIDs = carIDs[len(carIDs)-10:]
	}
	
	// Set cookie
	cookie := &http.Cookie{
		Name:     "viewed_cars",
		Value:    strings.Join(carIDs, ","),
		Path:     "/",
		MaxAge:   86400 * 30, // 30 days
		HttpOnly: true,
	}
	
	http.SetCookie(w, cookie)
}

// Helper function to generate recommendations based on user preferences
func generateRecommendations(allCars []ExtendedCarModel, preferences map[int]bool, currentCars []ExtendedCarModel) []ExtendedCarModel {
	if len(preferences) == 0 {
		return nil
	}
	
	// Get preferred attributes from viewed cars
	preferredManufacturers := make(map[int]bool)
	preferredCategories := make(map[int]bool)
	preferredTransmissions := make(map[string]bool)
	preferredDrivetrains := make(map[string]bool)
	
	for _, car := range allCars {
		if preferences[car.ID] {
			preferredManufacturers[car.ManufacturerID] = true
			preferredCategories[car.CategoryID] = true
			preferredTransmissions[car.Specifications.Transmission] = true
			preferredDrivetrains[car.Specifications.Drivetrain] = true
		}
	}
	
	// Create a map of cars in current view (to exclude)
	currentCarIDs := make(map[int]bool)
	for _, car := range currentCars {
		currentCarIDs[car.ID] = true
	}
	
	// Score each car
	type scoredCar struct {
		car   ExtendedCarModel
		score int
	}
	var scoredCars []scoredCar
	
	for _, car := range allCars {
		// Skip if already in preferences or current view
		if preferences[car.ID] || currentCarIDs[car.ID] {
			continue
		}
		
		score := 0
		
		// Score based on matching attributes
		if preferredManufacturers[car.ManufacturerID] {
			score += 3
		}
		if preferredCategories[car.CategoryID] {
			score += 3
		}
		if preferredTransmissions[car.Specifications.Transmission] {
			score += 2
		}
		if preferredDrivetrains[car.Specifications.Drivetrain] {
			score += 2
		}
		
		// Only include if has some match
		if score > 0 {
			scoredCars = append(scoredCars, scoredCar{car, score})
		}
	}
	
	// Sort by score (highest first)
	sort.Slice(scoredCars, func(i, j int) bool {
		return scoredCars[i].score > scoredCars[j].score
	})
	
	// Take top 4 recommendations
	var recommendations []ExtendedCarModel
	for i, sc := range scoredCars {
		if i >= 4 {
			break
		}
		recommendations = append(recommendations, sc.car)
	}
	
	return recommendations
}*/
