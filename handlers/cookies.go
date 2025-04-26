package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// getSelectedCarsFromCookie reads the "compare" cookie from the incoming HTTP request,
// decodes its contents, and returns a map of selected ExtendedCarModel instances.
// If the cookie is missing or corrupted, it returns an empty selection.
func GetSelectedCarsFromCookie(r *http.Request) (map[int]ExtendedCarModel, error) {
	// Attempt to retrieve the "compare" cookie
	cookie, err := r.Cookie("compare")
	if err != nil {
		// If no cookie is found, return an empty selection map without error
		if err == http.ErrNoCookie {
			return make(map[int]ExtendedCarModel), nil
		}
		// For other errors, wrap and return them
		return nil, fmt.Errorf("failed to read 'compare' cookie: %w", err)
	}

	// Decode the base64-encoded cookie value
	decoded, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		// Log decoding failure but continue gracefully with an empty selection
		HandlerStatusChannel <- fmt.Sprintf("Warning: failed to decode 'compare' cookie: %v", err)
		return make(map[int]ExtendedCarModel), nil
	}

	// Unmarshal the JSON data into a map of selected cars
	var cars map[int]ExtendedCarModel
	err = json.Unmarshal(decoded, &cars)
	if err != nil {
		// Log unmarshalling failure but continue gracefully with an empty selection
		HandlerStatusChannel <- fmt.Sprintf("Warning: failed to unmarshal 'compare' cookie data: %v", err)
		return make(map[int]ExtendedCarModel), nil
	}

	return cars, nil
}

// saveSelectedCarsToCookie saves the current selection of cars into a "compare" cookie
// by encoding it as JSON and then base64. The cookie is secured and valid for 24 hours.
func SaveSelectedCarsToCookie(w http.ResponseWriter, cars map[int]ExtendedCarModel) error {
	// Marshal the car selection into JSON format
	data, err := json.Marshal(cars)
	if err != nil {
		return fmt.Errorf("failed to marshal selected cars to JSON: %w", err)
	}

	// Encode the JSON string in base64 for safe storage in a cookie
	encoded := base64.StdEncoding.EncodeToString(data)

	// Set the cookie with security options (HttpOnly, SameSite)
	http.SetCookie(w, &http.Cookie{
		Name:     "compare",
		Value:    encoded,
		Expires:  time.Now().Add(24 * time.Hour), // Cookie valid for 1 day
		Path:     "/",                            // Cookie available throughout the site
		HttpOnly: true,                           // Prevent JavaScript access to the cookie
		SameSite: http.SameSiteLaxMode,           // Mitigate CSRF risks
	})

	// Notify via handler status channel
	HandlerStatusChannel <- "Comparison cookie set!"
	return nil
}

// getFiltersFromCookie reads and parses the "active_filters" cookie from the request.
// It returns a FilterState object containing the user's active filter selections.
// If the cookie is missing or corrupted, it falls back to empty/default filters.
func GetFiltersFromCookie(r *http.Request) (FilterState, error) {
	// Attempt to retrieve the "active_filters" cookie
	cookie, err := r.Cookie("active_filters")
	if err != nil {
		// If no cookie exists, return an empty filter state without error
		if err == http.ErrNoCookie {
			return FilterState{}, nil
		}
		// Return other cookie errors wrapped with context
		return FilterState{}, fmt.Errorf("error reading filter cookie: %w", err)
	}

	// Decode the base64-encoded cookie value
	decoded, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		// Log decoding error and return empty filters
		HandlerStatusChannel <- fmt.Sprintf("Warning: error decoding filter cookie: %v. Returning empty filters.", err)
		return FilterState{}, nil
	}

	// Unmarshal the JSON data into a FilterState object
	var filters FilterState
	err = json.Unmarshal(decoded, &filters)
	if err != nil {
		// Log unmarshalling error and return empty filters
		HandlerStatusChannel <- fmt.Sprintf("Warning: error unmarshalling filter cookie: %v. Returning empty filters.", err)
		return FilterState{}, nil
	}

	// Ensure all slice fields are initialized to empty slices, not nil,
	// to avoid unexpected nil reference issues elsewhere in the code.
	if filters.Manufacturers == nil {
		filters.Manufacturers = []string{}
	}
	if filters.Categories == nil {
		filters.Categories = []string{}
	}
	if filters.Years == nil {
		filters.Years = []string{}
	}
	if filters.Transmissions == nil {
		filters.Transmissions = []string{}
	}
	if filters.Drivetrains == nil {
		filters.Drivetrains = []string{}
	}

	// Notify that filters were successfully loaded
	HandlerStatusChannel <- fmt.Sprintf("Loaded filters from cookie: %+v", filters)
	return filters, nil
}

// saveFiltersToCookie saves the given filter state into the "active_filters" cookie.
// It ensures that empty fields are initialized correctly, encodes the data safely,
// and applies appropriate security settings to the cookie.
func SaveFiltersToCookie(w http.ResponseWriter, filters FilterState) error {
	// Ensure all slice fields are initialized to empty slices instead of nil.
	// This prevents JSON marshalling issues and guarantees consistent data structures when decoding.
	if filters.Manufacturers == nil {
		filters.Manufacturers = []string{}
	}
	if filters.Categories == nil {
		filters.Categories = []string{}
	}
	if filters.Years == nil {
		filters.Years = []string{}
	}
	if filters.Transmissions == nil {
		filters.Transmissions = []string{}
	}
	if filters.Drivetrains == nil {
		filters.Drivetrains = []string{}
	}

	// Marshal the FilterState struct into a JSON-formatted byte slice
	data, err := json.Marshal(filters)
	if err != nil {
		// Return a detailed error if marshalling fails
		return fmt.Errorf("error marshalling filters to JSON: %w", err)
	}

	// Encode the JSON data to base64 to ensure safe transmission and storage in a cookie
	encoded := base64.StdEncoding.EncodeToString(data)

	// Set the "active_filters" cookie with appropriate security settings
	http.SetCookie(w, &http.Cookie{
		Name:     "active_filters",
		Value:    encoded,
		Expires:  time.Now().Add(7 * 24 * time.Hour), // Cookie is valid for 7 days
		Path:     "/",                                // Cookie is available across the entire site
		HttpOnly: true,                               // Prevent client-side scripts from accessing the cookie
		SameSite: http.SameSiteLaxMode,               // Mitigate CSRF without blocking normal cross-site usage
	})

	// Notify via handler status channel that filters were successfully saved
	HandlerStatusChannel <- fmt.Sprintf("Saved filters to cookie: %+v", filters)
	return nil
}
