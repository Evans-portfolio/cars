package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// API endpoints
const (
	API_BASE_URL         	= "http://localhost:3000/api"
	CARS_ENDPOINT      		= "/models"
	MANUFACTURERS_ENDPOINT 	= "/manufacturers"
	CATEGORIES_ENDPOINT  	= "/categories"
	IMAGES_ENDPOINT      	= "/images"
)

// CarModels represents the data format of the car models API
type CarModels struct {
	ID             int    		`json:"id"`
	Name           string 		`json:"name"`
	ManufacturerID int    		`json:"manufacturerId"`
	CategoryID     int    		`json:"categoryId"`
	Year           int    		`json:"year"`
	Specifications struct {
		Engine       string 	`json:"engine"`
		Horsepower   int    	`json:"horsepower"`
		Transmission string 	`json:"transmission"`
		Drivetrain   string 	`json:"drivetrain"`
	} `json:"specifications"`
	Image string `json:"image"`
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

// ExtendedCarModel adds additional fields for display
type ExtendedCarModel struct {
	CarModels
	ManufacturerName string
	CategoryName     string
	IsSelected       bool
	ImageURL         string
}

// Generic fetch for any data type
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

func enrichCar(car CarModels, manufacturers []Manufacturer, categories []Category, selected map[int]ExtendedCarModel) ExtendedCarModel {
	enhanced := ExtendedCarModel{
		CarModels: car,
		ImageURL:  fmt.Sprintf("%s%s/%s", API_BASE_URL, IMAGES_ENDPOINT, car.Image),
	}

	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			enhanced.ManufacturerName = m.Name
			break
		}
	}

	for _, c := range categories {
		if c.ID == car.CategoryID {
			enhanced.CategoryName = c.Name
			break
		}
	}

	_, enhanced.IsSelected = selected[car.ID]
	return enhanced
}

// Clean query parsing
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
		view = "grid"
	}
	return
}

// Filtering cars using clearer logic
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

// Cookie utilities
func getSelectedCarsFromCookie(r *http.Request) (map[int]ExtendedCarModel, error) {
	cookie, err := r.Cookie("compare")
	if err != nil {
		return make(map[int]ExtendedCarModel), nil // No cookie = empty selection
	}

	var cars map[int]ExtendedCarModel
	err = json.Unmarshal([]byte(cookie.Value), &cars)
	if err != nil {
		return nil, err
	}
	return cars, nil
}

func saveSelectedCarsToCookie(w http.ResponseWriter, cars map[int]ExtendedCarModel) error {
	data, err := json.Marshal(cars)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:    "compare",
		Value:   string(data),
		Expires: time.Now().Add(24 * time.Hour),
		Path:    "/",
	})
	return nil
}

// Main Handlers

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	cars, _ := fetchData[CarModels](CARS_ENDPOINT)
	manufacturers, _ := fetchData[Manufacturer](MANUFACTURERS_ENDPOINT)
	categories, _ := fetchData[Category](CATEGORIES_ENDPOINT)
	selectedCars, _ := getSelectedCarsFromCookie(r)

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
	}
	tmpl.Execute(w, data)
}

func ToggleCompareHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	carID, _ := strconv.Atoi(r.FormValue("id"))
	selectedCars, _ := getSelectedCarsFromCookie(r)

	if _, exists := selectedCars[carID]; exists {
		delete(selectedCars, carID)
	} else if r.FormValue("action") == "add" {
		if len(selectedCars) >= 3 {
			http.Error(w, "Can only compare up to 3 cars", http.StatusBadRequest)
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
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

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
		http.NotFound(w, r)
		return
	}

	tmpl := template.Must(template.ParseFiles("static/index.html"))
	tmpl.Execute(w, foundCar)
}
