package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cars/helpers" // Oletan, että tämä sisältää virhesivun renderöinnin
)

// HandlerStatusChannel transmits status messages (e.g., for logging or diagnostics)
// from handlers or other parts of the application.
var HandlerStatusChannel = make(chan string)

// HandlerErrorChannel transmits HTTP error status codes encountered during request handling.
var HandlerErrorChannel = make(chan int)

// --- Handler-functions ---

// IndexHandler handles the homepage rendering.
// It loads car data, manages filters (both from URL and cookies), enriches car data,
// and finally renders the page with the prepared template.
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// --- Fetch base car data from the API ---
	cars, err := FetchData[CarModels](CarsEndpoint)
	if err != nil {
		// Handle API fetch error by showing an error page and signaling an internal server error
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car models")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	// Fetch manufacturers data
	manufacturers, err := FetchData[Manufacturer](ManufacturersEndpoint)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car manufacturers")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	// Fetch car categories data
	categories, err := FetchData[Category](CategoriesEndpoint)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car types")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	// Load cars selected for comparison from the "compare" cookie
	selectedCars, err := GetSelectedCarsFromCookie(r)
	if err != nil {
		// If there is an error, log it but continue with an empty selection
		HandlerStatusChannel <- fmt.Sprintf("Warning: could not load comparison cars cookie: %v", err)
		selectedCars = make(map[int]ExtendedCarModel)
	}

	// Extract all unique model years from the cars list for the year filter dropdown
	uniqueYears := GetUniqueYears(cars)

	// --- Filter management section ---
	var currentFilters FilterState
	urlQuery := r.URL.Query()

	// Detect whether any filters are present in the URL parameters
	hasURLFilters := len(urlQuery) > 0 && (urlQuery.Get("search") != "" ||
		len(urlQuery["manufacturer"]) > 0 ||
		len(urlQuery["category"]) > 0 ||
		len(urlQuery["year"]) > 0 ||
		len(urlQuery["transmission"]) > 0 ||
		len(urlQuery["drivetrain"]) > 0)

	if hasURLFilters {
		// Filters found in URL parameters — prioritize them
		HandlerStatusChannel <- "Applying filters from URL parameters"
		search, manus, cats, years, trans, drives, _ := ExtractFilters(r)
		currentFilters = FilterState{
			Search:        search,
			Manufacturers: manus,
			Categories:    cats,
			Years:         years,
			Transmissions: trans,
			Drivetrains:   drives,
		}
		// Save the new filters into a cookie for future sessions
		err = SaveFiltersToCookie(w, currentFilters)
		if err != nil {
			HandlerStatusChannel <- fmt.Sprintf("Error saving filters to cookie: %v", err)
		}
	} else {
		// No filters in URL — fallback to filters stored in cookies
		HandlerStatusChannel <- "Loading filters from cookie (no URL filters detected)"
		currentFilters, err = GetFiltersFromCookie(r)
		if err != nil {
			HandlerStatusChannel <- fmt.Sprintf("Error getting filters from cookie: %v. Using empty filters.", err)
			currentFilters = FilterState{}
		}
	}

	// --- View mode management (grid or list) ---
	// View mode is always taken from URL query parameters
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "grid" // Default view mode
	}

	// --- Car data enrichment and filtering ---
	// Enrich each car model with manufacturer and category names, and image URLs
	enhancedCars := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		enhancedCars = append(enhancedCars, EnrichCar(car, manufacturers, categories, selectedCars))
	}

	// Apply active filters to the enriched car list
	filteredCars := FilterCars(
		enhancedCars,
		currentFilters.Search,
		currentFilters.Manufacturers,
		currentFilters.Categories,
		currentFilters.Years,
		currentFilters.Transmissions,
		currentFilters.Drivetrains,
	)

	// --- Pagination ---
	const carsPerPage = 10
	page := 1 // Default to first page

	// Get page from query parameters
	if pageParam := r.URL.Query().Get("page"); pageParam != "" {
		if pageNum, err := strconv.Atoi(pageParam); err == nil && pageNum > 0 {
			page = pageNum
		}
	}

	// Calculate total pages
	totalCars := len(filteredCars)
	totalPages := (totalCars + carsPerPage - 1) / carsPerPage // Ceiling division

	// Ensure page is within valid range
	if page > totalPages && totalPages > 0 {
		page = totalPages
	}

	// Calculate start and end index for slicing
	startIndex := (page - 1) * carsPerPage
	endIndex := startIndex + carsPerPage
	if endIndex > totalCars {
		endIndex = totalCars
	}

	// Slice cars for current page
	var paginatedCars []ExtendedCarModel
	if startIndex < totalCars {
		paginatedCars = filteredCars[startIndex:endIndex]
	} else {
		paginatedCars = []ExtendedCarModel{} // Empty slice if page is out of range
	}

	// --- URL builder for pagination ---
	// buildURLWithPage creates a URL with the current query parameters but replaces the page parameter
	buildURLWithPage := func(r *http.Request, page int) string {
		// Get a copy of the current query values
		q := r.URL.Query()
		
		// Set the page parameter
		q.Set("page", strconv.Itoa(page))
		
		// Return the updated URL with query string
		return "?" + q.Encode()
	}

	// Create a closure for the template to use
	buildPaginationURL := func(page int) string {
		return buildURLWithPage(r, page)
	}

	// --- Prepare and parse the HTML template ---
	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		// Helper function to check if a given value is selected in the filter
		"isFilterSelected": func(filterValues []string, valueToCheck string) bool {
			for _, v := range filterValues {
				if strings.EqualFold(v, valueToCheck) {
					return true
				}
			}
			return false
		},
		// Helper to get the manufacturer name by ID
		"getManufacturerName": func(idStr string, manuList []Manufacturer) string {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return "Unknown"
			}
			for _, m := range manuList {
				if m.ID == id {
					return m.Name
				}
			}
			return "Unknown"
		},
		// Helper to get the category name by ID
		"getCategoryName": func(idStr string, catList []Category) string {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return "Unknown"
			}
			for _, c := range catList {
				if c.ID == id {
					return c.Name
				}
			}
			return "Unknown"
		},
		// Add these helper functions for pagination
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b int) int {
			return a * b
		},
		"min": func(a, b int) int {
			if a < b {
				return a
			}
			return b
		},
		"paginationRange": func(currentPage, totalPages int) []int {
			var pages []int
			
			// Show maximum 5 page numbers
			start := currentPage - 2
			if start < 1 {
				start = 1
			}
			
			end := start + 4
			if end > totalPages {
				end = totalPages
				// Adjust start to still show 5 pages if possible
				start = end - 4
				if start < 1 {
					start = 1
				}
			}
			
			for i := start; i <= end; i++ {
				pages = append(pages, i)
			}
			
			return pages
		},
	}).ParseFiles("static/index.html"))

	// --- Prepare the data to be injected into the template ---
	data := map[string]interface{}{
		"PageData": helpers.PageData{
			Title:      "Cars Viewer",
			Message:    "Discover your perfect ride",
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
			ErrorMsg:   "",
		},
		"Cars":             paginatedCars,
		"Manufacturers":    manufacturers,
		"Categories":       categories,
		"SelectedCars":     selectedCars,
		"ViewMode":         view,
		"Years":            uniqueYears,
		"ActiveFilters":    currentFilters,
		"AllTransmissions": []string{"Automatic", "Manual"},
		"AllDrivetrains":   []string{"Front-Wheel Drive", "Rear-Wheel Drive", "All-Wheel Drive"},
		// Add pagination data
		"Pagination": map[string]interface{}{
			"CurrentPage": page,
			"TotalPages":  totalPages,
			"TotalCars":   totalCars,
		},
		"BuildPaginationURL": buildPaginationURL,
	}

	// --- Execute the template and render the page ---
	err = tmpl.Execute(w, data)
	if err != nil {
		// Handle template execution error
		http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}
}

// ToggleCompareHandler adds or removes a car from the comparison list using cookies.
func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	carIDStr := r.URL.Query().Get("id")
	action := r.URL.Query().Get("action")

	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusBadRequest, "Invalid car ID")
		HandlerErrorChannel <- http.StatusBadRequest
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("ToggleCompareHandler: carID=%d, action=%s", carID, action)

	selectedCars, _ := GetSelectedCarsFromCookie(r)
	HandlerStatusChannel <- fmt.Sprintf("Before toggle, selected: %+v", selectedCars)

	if _, exists := selectedCars[carID]; exists {
		delete(selectedCars, carID)
		HandlerStatusChannel <- fmt.Sprintf("Car ID %d removed from selection", carID)
	} else if action == "add" {
		if len(selectedCars) >= 7 {
			helpers.RenderErrorPage(w, http.StatusBadRequest, "Can only compare up to 7 cars")
			HandlerErrorChannel <- http.StatusBadRequest
			return
		}

		// Fetch necessary data with error checking
		cars, err := FetchData[CarModels](CarsEndpoint)
		if err != nil {
			helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to fetch cars")
			HandlerErrorChannel <- http.StatusInternalServerError
			return
		}
		manufacturers, err := FetchData[Manufacturer](ManufacturersEndpoint)
		if err != nil {
			helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to fetch manufacturers")
			HandlerErrorChannel <- http.StatusInternalServerError
			return
		}
		categories, err := FetchData[Category](CategoriesEndpoint)
		if err != nil {
			helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to fetch categories")
			HandlerErrorChannel <- http.StatusInternalServerError
			return
		}

		// Add the car
		found := false
		for _, car := range cars {
			if car.ID == carID {
				selectedCars[carID] = EnrichCar(car, manufacturers, categories, selectedCars)
				found = true
				break
			}
		}

		if !found {
			helpers.RenderErrorPage(w, http.StatusNotFound, "Car not found")
			HandlerErrorChannel <- http.StatusNotFound
			return
		}

		HandlerStatusChannel <- fmt.Sprintf("Car ID %d added to selection", carID)
	}

	if err := SaveSelectedCarsToCookie(w, selectedCars); err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to save selection")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	// Check referer before redirecting
	referer := r.Referer()
	if referer == "" {
		http.Error(w, "Bad Request: Missing Referer header", http.StatusBadRequest)
		HandlerErrorChannel <- http.StatusBadRequest
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("Redirecting back to %s", referer)
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
	// Extract car ID from query parameters
	carIDStr := r.URL.Query().Get("id")
	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		http.Error(w, "Invalid car ID", http.StatusBadRequest)
		return
	}

	// Fetch all cars data
	cars, err := FetchData[CarModels](CarsEndpoint)
	if err != nil {
		http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
		return
	}

	// Fetch manufacturers and categories (errors ignored as not critical)
	manufacturers, _ := FetchData[Manufacturer](ManufacturersEndpoint)
	categories, _ := FetchData[Category](CategoriesEndpoint)

	// Load selected cars from cookie
	//selectedCars, _ := GetSelectedCarsFromCookie(r)

	selectedCars := make(map[int]ExtendedCarModel)

	if cookieCars, err := GetSelectedCarsFromCookie(r); err == nil {
		selectedCars = cookieCars
	}

	// Search for the specific car by ID
	var selectedCar ExtendedCarModel
	found := false
	for _, car := range cars {
		if car.ID == carID {
			selectedCar = EnrichCar(car, manufacturers, categories, selectedCars)
			found = true
			break
		}
	}

	// If car was not found, return 404
	if !found {
		http.Error(w, "Car not found", http.StatusNotFound)
		return
	}

	// Check if the car is selected for comparison
	_, isSelected := selectedCars[carID]
	if _, exists := selectedCars[carID]; exists {
		isSelected = true
	}

	// Parse the car detail HTML template
	tmpl := template.Must(template.ParseFiles("static/car-detail.html"))

	// Prepare template data
	data := map[string]interface{}{
		"Car":        selectedCar,
		"IsSelected": isSelected,
	}

	// Execute the template and render the page
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// ClearCompareHandler clears the comparison list by resetting the cookie.
func ClearCompareHandler(w http.ResponseWriter, r *http.Request) {
	// Save an empty comparison list to the cookie
	SaveSelectedCarsToCookie(w, make(map[int]ExtendedCarModel))
	HandlerStatusChannel <- "Comparison list cleared"

	// Redirect user back to the referring page or homepage
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// ComparePageHandler renders the page showing all selected cars for comparison.
func ComparePageHandler(w http.ResponseWriter, r *http.Request) {
	// Load selected cars from cookie
	selectedCars, err := GetSelectedCarsFromCookie(r)
	if err != nil {
		errorMsg := fmt.Sprintf("Error reading cookie: %v", err)
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerStatusChannel <- errorMsg
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("Number of cars selected for comparison: %d", len(selectedCars))

	// If no cars are selected, redirect to homepage
	if len(selectedCars) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Prepare car list for the template
	cars := make([]ExtendedCarModel, 0, len(selectedCars))
	for _, car := range selectedCars {
		cars = append(cars, car)
	}

	// Parse the comparison page template
	tmpl := template.Must(template.ParseFiles("static/compare.html"))

	// Execute the template with selected cars
	data := map[string]interface{}{
		"Cars": cars,
	}
	tmpl.Execute(w, data)
}

// RemoveFilterHandler removes a specific filter or all filters from the cookie.
func RemoveFilterHandler(w http.ResponseWriter, r *http.Request) {
	// Extract filter type and value to remove from query parameters
	filterType := r.URL.Query().Get("type")
	filterValue := r.URL.Query().Get("value")

	if filterType == "" {
		http.Error(w, "Missing filter type", http.StatusBadRequest)
		return
	}

	// Load current filters from cookie
	currentFilters, err := GetFiltersFromCookie(r)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Error getting filters for removal: %v", err)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("Attempting to remove filter: type=%s, value=%s", filterType, filterValue)

	// Remove the specific filter value based on filter type
	switch filterType {
	case "search":
		currentFilters.Search = ""
	case "manufacturer":
		currentFilters.Manufacturers = RemoveValue(currentFilters.Manufacturers, filterValue)
	case "category":
		currentFilters.Categories = RemoveValue(currentFilters.Categories, filterValue)
	case "year":
		currentFilters.Years = RemoveValue(currentFilters.Years, filterValue)
	case "transmission":
		currentFilters.Transmissions = RemoveValue(currentFilters.Transmissions, filterValue)
	case "drivetrain":
		currentFilters.Drivetrains = RemoveValue(currentFilters.Drivetrains, filterValue)
	case "all":
		currentFilters = FilterState{}
		HandlerStatusChannel <- "Removing all active filters"
	default:
		http.Error(w, "Invalid filter type", http.StatusBadRequest)
		return
	}

	// Save the updated filters back to cookie
	err = SaveFiltersToCookie(w, currentFilters)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Error saving filters after removal: %v", err)
	}

	// Redirect back to referring page without query parameters, or to homepage
	redirectURL := "/"
	referer := r.Referer()
	if referer != "" {
		refURL, parseErr := url.Parse(referer)
		if parseErr == nil {
			refURL.RawQuery = ""
			redirectURL = refURL.String()
		}
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}