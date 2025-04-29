package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// getUniqueYears extracts all unique manufacturing years from a slice of CarModels.
// It returns a new slice containing these unique years, sorted in ascending order.
func GetUniqueYears(cars []CarModels) []int {
	// Use a map to efficiently store and check for the uniqueness of years.
	// The boolean value doesn't matter; presence of the key indicates uniqueness.
	uniqueYears := make(map[int]bool)

	// Iterate over each car in the input slice.
	for _, car := range cars {
		// Add the car's year as a key to the map. If already present, it has no effect.
		uniqueYears[car.Year] = true
	}

	// Create a slice to hold the unique years extracted from the map keys.
	// Pre-allocate capacity based on the number of unique years for efficiency.
	years := make([]int, 0, len(uniqueYears))

	// Iterate over the keys (unique years) in the map.
	for year := range uniqueYears {
		// Append each unique year to the slice.
		years = append(years, year)
	}

	// Sort the slice of years numerically in ascending order.
	sort.Ints(years)

	// Return the sorted slice of unique years.
	return years
}

// fetchData performs a GET request to the specified API endpoint and decodes the JSON response.
// It is a generic function capable of decoding the response into a slice of any specified type `T`.
func FetchData[T any](endpoint string) ([]T, error) {
	// Construct the full URL by appending the endpoint to the base API URL.
	url := APIBaseURL + endpoint

	// Perform an HTTP GET request to the constructed URL.
	resp, err := http.Get(url)
	if err != nil {
		// Return an error if the HTTP request itself fails (e.g., network issue, DNS resolution failure).
		// Wrap the original error for more context.
		return nil, fmt.Errorf("HTTP GET request to %s failed: %w", url, err)
	}
	// Ensure the response body is closed when the function returns, regardless of success or failure.
	defer resp.Body.Close()

	// Check if the HTTP status code indicates success (e.g., 200 OK).
	if resp.StatusCode != http.StatusOK {
		// Return an error if the API returned a non-successful status code.
		return nil, fmt.Errorf("API returned non-OK status: %d for URL %s", resp.StatusCode, url)
	}

	// Prepare a slice of the target type `T` to hold the decoded data.
	var data []T
	// Create a new JSON decoder for the response body and decode the JSON array into the data slice.
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil { // Return an error if JSON decoding fails (e.g., malformed JSON, type mismatch).
		return nil, fmt.Errorf("failed to decode JSON from %s: %w", url, err) // Wrap the original error for more context.
	}

	return data, nil // Return the successfully decoded data slice and a nil error.
}

// onAutomaticTransmission determines if a given transmission type should be classified as "Automatic".
func OnAutomaticTransmission(transmission string) bool {
	automatics := []string{
		"10-speed Automatic",
		"6-speed Automatic",
		"7-speed Automatic",
		"7-speed Dual Clutch",
		"7-speed Dual-Clutch",
		"8-speed Automatic",
		"8-speed Dual Clutch",
		"9-speed Automatic",
		"CVT",
		"Single-Speed",
	}
	for _, auto := range automatics {
		if strings.EqualFold(transmission, auto) {
			return true
		}
	}
	return false
}

// contains function checks that if string is in slice (case-insensitive).
func Contains(slice []string, val string) bool {
	for _, item := range slice {
		if strings.EqualFold(item, val) {
			return true
		}
	}
	return false
}

// removeValue removes a value (case-insensitive) from a slice of strings.
func RemoveValue(slice []string, valueToRemove string) []string {
	if slice == nil {
		return []string{}
	}
	newSlice := make([]string, 0, len(slice))
	for _, item := range slice {
		// Only add items that do not match the value to remove
		if !strings.EqualFold(item, valueToRemove) {
			newSlice = append(newSlice, item)
		}
	}
	return newSlice
}

// enrichCar enriches a CarModels instance with manufacturer and category names,
// builds the image URL, and marks the car as selected if it appears in the selection map.
func EnrichCar(car CarModels, manufacturers []Manufacturer, categories []Category, selected map[int]ExtendedCarModel) ExtendedCarModel {
	enhanced := ExtendedCarModel{
		CarModels: car,
		ImageURL:  fmt.Sprintf("%s%s/%s", APIBaseURL, ImagesEndpoint, car.Image),
	}

	// Lookup and assign manufacturer details
	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			enhanced.ManufacturerName = m.Name
			enhanced.Country = m.Country
			enhanced.FoundingYear = m.FoundingYear
			break
		}
	}

	// Lookup and assign category name
	for _, c := range categories {
		if c.ID == car.CategoryID {
			enhanced.CategoryName = c.Name
			break
		}
	}

	// Mark the car as selected if it exists in the selected map
	_, enhanced.IsSelected = selected[car.ID]
	return enhanced
}

// extractFilters cleanly extracts filter parameters from an HTTP request's URL query string.
func ExtractFilters(r *http.Request) (search string, manuIDs, catIDs, years, trans, drive []string, view string) {
	q := r.URL.Query()

	// Extract individual query parameters
	search = q.Get("search")
	manuIDs = q["manufacturer"]
	catIDs = q["category"]
	years = q["year"]
	trans = q["transmission"]
	drive = q["drivetrain"]
	view = q.Get("view")

	// Set default view mode if not specified
	if view == "" {
		view = "grid"
	}

	return
}

// filterCars filters the list of cars based on the provided filter criteria.
// It matches against search keywords, manufacturer IDs, category IDs,
// manufacturing years, transmission type ("Automatic" or "Manual"), and drivetrain type.
func FilterCars(cars []ExtendedCarModel, search string, manuIDs, catIDs, years, trans, drive []string) []ExtendedCarModel {
	filtered := make([]ExtendedCarModel, 0, len(cars))

	hasSearch := search != ""
	searchLower := strings.ToLower(search)
	hasManuIDs := len(manuIDs) > 0
	hasCatIDs := len(catIDs) > 0
	hasYears := len(years) > 0
	hasTrans := len(trans) > 0
	hasDrive := len(drive) > 0

	wantedAutomatic := Contains(trans, "Automatic")
	wantedManual := Contains(trans, "Manual")

	for _, car := range cars {
		// Prepare lowercase fields once
		nameLower := strings.ToLower(car.Name)
		manufacturerLower := strings.ToLower(car.ManufacturerName)
		categoryLower := strings.ToLower(car.CategoryName)
		transmissionLower := strings.ToLower(car.Specifications.Transmission)
		drivetrainLower := strings.ToLower(car.Specifications.Drivetrain)
		engineLower := strings.ToLower(car.Specifications.Engine)
		yearStr := strconv.Itoa(car.Year)
		horsepowerStr := strconv.Itoa(car.Specifications.Horsepower)

		// Broad search across multiple fields
		if hasSearch {
			if !(
				strings.Contains(nameLower, searchLower) ||
					strings.Contains(manufacturerLower, searchLower) ||
					strings.Contains(categoryLower, searchLower) ||
					strings.Contains(yearStr, searchLower) ||
					strings.Contains(transmissionLower, searchLower) ||
					strings.Contains(drivetrainLower, searchLower) ||
					strings.Contains(engineLower, searchLower) ||
					strings.Contains(horsepowerStr, searchLower)) {
				continue
			}
		}

		// Filter by selected manufacturer IDs
		if hasManuIDs && !Contains(manuIDs, strconv.Itoa(car.ManufacturerID)) {
			continue
		}

		// Filter by selected category IDs
		if hasCatIDs && !Contains(catIDs, strconv.Itoa(car.CategoryID)) {
			continue
		}

		// Filter by selected manufacturing years
		if hasYears && !Contains(years, yearStr) {
			continue
		}

		// Filter by transmission type
		if hasTrans {
			isAutomatic := OnAutomaticTransmission(car.Specifications.Transmission)
			if (isAutomatic && !wantedAutomatic) || (!isAutomatic && !wantedManual) {
				continue
			}
		}

		// Filter by drivetrain
		if hasDrive && !Contains(drive, car.Specifications.Drivetrain) {
			continue
		}

		// Passed all filters
		filtered = append(filtered, car)
	}

	return filtered
}
/*
Some old variations of FilterCars

func FilterCars(cars []ExtendedCarModel, search string, manuIDs, catIDs, years, trans, drive []string) []ExtendedCarModel {
    filtered := make([]ExtendedCarModel, 0, len(cars))

    // If search is empty, no need to check it
    hasSearch := search != ""
    searchLower := strings.ToLower(search)

    for _, car := range cars {
        // Process search criteria - search across multiple fields if search term exists
        if hasSearch {
            // Check if search term appears in any of the searchable fields
            nameMatch := strings.Contains(strings.ToLower(car.Name), searchLower)
            manufacturerMatch := strings.Contains(strings.ToLower(car.ManufacturerName), searchLower)
            categoryMatch := strings.Contains(strings.ToLower(car.CategoryName), searchLower)
            yearMatch := strings.Contains(strings.ToLower(strconv.Itoa(car.Year)), searchLower)
            transmissionMatch := strings.Contains(strings.ToLower(car.Specifications.Transmission), searchLower)
            drivetrainMatch := strings.Contains(strings.ToLower(car.Specifications.Drivetrain), searchLower)
            engineMatch := strings.Contains(strings.ToLower(car.Specifications.Engine), searchLower)
            horsepowerMatch := strings.Contains(strconv.Itoa(car.Specifications.Horsepower), searchLower)

            // Skip this car if it doesn't match the search term in any field
            if !nameMatch && !manufacturerMatch && !categoryMatch && !yearMatch && 
               !transmissionMatch && !drivetrainMatch && !engineMatch && !horsepowerMatch {
                continue
            }
        }

        // Apply other filters...

        // If all filters match, add the car to the result
        filtered = append(filtered, car)
    }

    return filtered
}
func FilterCars(cars []ExtendedCarModel, search string, manuIDs, catIDs, years, trans, drive []string) []ExtendedCarModel {
	filtered := make([]ExtendedCarModel, 0, len(cars))

	for _, car := range cars {
		// Filter by search keyword in the car's name (case-insensitive)
		if search != "" && !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) {
			continue
		}

		// Filter by selected manufacturer IDs
		if len(manuIDs) > 0 && !Contains(manuIDs, strconv.Itoa(car.ManufacturerID)) {
			continue
		}

		// Filter by selected category IDs
		if len(catIDs) > 0 && !Contains(catIDs, strconv.Itoa(car.CategoryID)) {
			continue
		}

		// Filter by selected manufacturing years
		if len(years) > 0 && !Contains(years, strconv.Itoa(car.Year)) {
			continue
		}

		// Filter by transmission type (Automatic / Manual classification)
		if len(trans) > 0 {
			isAutomatic := OnAutomaticTransmission(car.Specifications.Transmission)
			wantedAutomatic := Contains(trans, "Automatic")
			wantedManual := Contains(trans, "Manual")

			// If the car's transmission does not match the desired transmission types, skip
			if (isAutomatic && !wantedAutomatic) || (!isAutomatic && !wantedManual) {
				continue
			}
		}

		// Filter by selected drivetrain types
		if len(drive) > 0 && !Contains(drive, car.Specifications.Drivetrain) {
			continue
		}

		// If all filters match, add the car to the result
		filtered = append(filtered, car)
	}

	return filtered
}*/

