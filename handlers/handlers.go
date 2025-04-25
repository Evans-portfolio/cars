package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"cars/helpers" // Oletan, että tämä sisältää virhesivun renderöinnin
)

// --- Globaalit muuttujat ja vakiot ---

// HandlerStatusChannel välittää ohjelman tilatietoja lokitusta ja diagnostiikkaa varten.
var HandlerStatusChannel = make(chan string)

// HandlerErrorChannel välittää HTTP-virhekoodit.
var HandlerErrorChannel = make(chan int)

// API-päätepisteet ulkoisen rajapinnan dataa varten.
const (
	APIBaseURL            = "http://localhost:3000/api" // Ulkoisen API:n perus-URL.
	CarsEndpoint          = "/models"                   // Autojen mallien päätepiste.
	ManufacturersEndpoint = "/manufacturers"            // Autonvalmistajien päätepiste.
	CategoriesEndpoint    = "/categories"               // Autojen kategorioiden päätepiste.
	ImagesEndpoint        = "/images"                   // Autojen kuvien päätepiste.
)

// --- Tietorakenteet (Structs) ---

// CarModels kuvaa automallin rakennetta API:sta saatavassa muodossa.
// Sisältää perustiedot ja sisäkkäisen spesifikaatio-osan.
type CarModels struct {
	ID             int      `json:"id"`             // Auton mallin yksilöllinen tunniste.
	Name           string   `json:"name"`           // Auton mallin nimi.
	ManufacturerID int      `json:"manufacturerId"` // Viite valmistajaan (Manufacturer.ID).
	CategoryID     int      `json:"categoryId"`     // Viite kategoriaan (Category.ID).
	Year           int      `json:"year"`           // Auton mallin valmistusvuosi.
	Specifications struct { // Auton tekniset tiedot.
		Engine       string `json:"engine"`       // Moottorin tyyppi.
		Horsepower   int    `json:"horsepower"`   // Moottorin teho (hevosvoimina).
		Transmission string `json:"transmission"` // Vaihteiston tyyppi (esim. Automaatti, Manuaali).
		Drivetrain   string `json:"drivetrain"`   // Vetotapa (esim. Etuveto, Takaveto, Neliveto).
	} `json:"specifications"`
	Image string `json:"image"` // Auton kuvan tiedostonimi tai polku.
}

// Manufacturer kuvaa autonvalmistajaa API:sta saatavassa muodossa.
// Käytetään ihmisluettavien nimien näyttämiseen.
type Manufacturer struct {
	ID           int    `json:"id"`           // Valmistajan yksilöllinen tunniste.
	Name         string `json:"name"`         // Valmistajan nimi.
	Country      string `json:"country"`      // Valmistajan kotimaa.
	FoundingYear int    `json:"foundingYear"` // Valmistajan perustamisvuosi.
}

// Category kuvaa ajoneuvon kategoriaa/tyyppiä API:sta saatavassa muodossa.
// Esim. SUV, Sedan, Truck jne.
type Category struct {
	ID   int    `json:"id"`   // Kategorian yksilöllinen tunniste.
	Name string `json:"name"` // Kategorian nimi.
}

// ExtendedCarModel laajentaa CarModels-rakennetta näyttötiedolla.
// Lisää ihmisluettavan valmistajan ja kategorian nimen,
// tiedon vertailuun valinnasta sekä täydellisen kuvan URL:n.
type ExtendedCarModel struct {
	CarModels               // Upotettu CarModels-rakenne.
	ManufacturerName string // Valmistajan ihmisluettava nimi.
	CategoryName     string // Kategorian ihmisluettava nimi.
	IsSelected       bool   // Onko auto valittu vertailuun.
	ImageURL         string // Täydellinen URL auton kuvaan.
	Country          string // Valmistajan kotimaa.
	FoundingYear     int    // Valmistajan perustamisvuosi.
}

// FilterState säilyttää aktiiviset suodatinkriteerit.
type FilterState struct {
	Search        string   `json:"search,omitempty"`
	Manufacturers []string `json:"manufacturers,omitempty"` // Valmistajien ID:t merkkijonoina.
	Categories    []string `json:"categories,omitempty"`    // Kategorioiden ID:t merkkijonoina.
	Years         []string `json:"years,omitempty"`
	Transmissions []string `json:"transmissions,omitempty"`
	Drivetrains   []string `json:"drivetrains,omitempty"`
}

// --- Yleiskäyttöiset funktiot ---

// fetchData on geneerinen funktio minkä tahansa datatyypin hakemiseen API:sta.
func fetchData[T any](endpoint string) ([]T, error) {
	url := APIBaseURL + endpoint
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP GET request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned non-OK status: %d", resp.StatusCode)
	}

	var data []T
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode JSON from %s: %w", url, err)
	}
	return data, nil
}

// getUniqueYears poimii ja sortteeraa uniikit valmistusvuodet CarModels-slice:sta.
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

// enrichCar täydentää CarModel-instanssin valmistajan ja kategorian nimillä sekä luo kuvan URL:n.
func enrichCar(car CarModels, manufacturers []Manufacturer, categories []Category, selected map[int]ExtendedCarModel) ExtendedCarModel {
	enhanced := ExtendedCarModel{
		CarModels: car,
		ImageURL:  fmt.Sprintf("%s%s/%s", APIBaseURL, ImagesEndpoint, car.Image),
	}

	// Valmistajan nimen haku
	for _, m := range manufacturers {
		if m.ID == car.ManufacturerID {
			enhanced.ManufacturerName = m.Name
			enhanced.Country = m.Country
			enhanced.FoundingYear = m.FoundingYear
			break
		}
	}

	// Kategorian nimen haku
	for _, c := range categories {
		if c.ID == car.CategoryID {
			enhanced.CategoryName = c.Name
			break
		}
	}

	// Merkitään valituksi vertailua varten, jos ID löytyy selected-kartasta
	_, enhanced.IsSelected = selected[car.ID]
	return enhanced
}

// extractFilters poimii suodattimet siististi HTTP-pyynnön URL-parametreista.
func extractFilters(r *http.Request) (search string, manuIDs, catIDs, years, trans, drive []string, view string) {
	q := r.URL.Query()
	search = q.Get("search")
	manuIDs = q["manufacturer"]
	catIDs = q["category"]
	years = q["year"]
	trans = q["transmission"]
	drive = q["drivetrain"]
	view = q.Get("view")
	if view == "" {
		view = "grid"
	}
	return
}

// filterCars suodattaa autot annettujen suodattimien perusteella.
func filterCars(cars []ExtendedCarModel, search string, manuIDs, catIDs, years, trans, drive []string) []ExtendedCarModel {
	filtered := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		if search != "" && !strings.Contains(strings.ToLower(car.Name), strings.ToLower(search)) {
			continue
		}
		if len(manuIDs) > 0 && !contains(manuIDs, strconv.Itoa(car.ManufacturerID)) {
			continue
		}
		if len(catIDs) > 0 && !contains(catIDs, strconv.Itoa(car.CategoryID)) {
			continue
		}
		if len(years) > 0 && !contains(years, strconv.Itoa(car.Year)) {
			continue
		}
		if len(trans) > 0 && !contains(trans, car.Specifications.Transmission) {
			continue
		}
		if len(drive) > 0 && !contains(drive, car.Specifications.Drivetrain) {
			continue
		}
		filtered = append(filtered, car)
	}
	return filtered
}

// contains tarkistaa, onko merkkijono slice:ssa (case-insensitive).
func contains(slice []string, val string) bool {
	for _, item := range slice {
		if strings.EqualFold(item, val) {
			return true
		}
	}
	return false
}

// getSelectedCarsFromCookie lukee vertailuun valitut autot evästeestä.
func getSelectedCarsFromCookie(r *http.Request) (map[int]ExtendedCarModel, error) {
	cookie, err := r.Cookie("compare")
	if err != nil {
		if err == http.ErrNoCookie {
			return make(map[int]ExtendedCarModel), nil
		}
		return nil, fmt.Errorf("failed to read 'compare' cookie: %w", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Warning: failed to decode 'compare' cookie: %v", err)
		return make(map[int]ExtendedCarModel), nil
	}

	var cars map[int]ExtendedCarModel
	err = json.Unmarshal(decoded, &cars)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Warning: failed to unmarshal 'compare' cookie data: %v", err)
		return make(map[int]ExtendedCarModel), nil
	}

	return cars, nil
}

// saveSelectedCarsToCookie tallentaa vertailuun valitut autot evästeeseen.
func saveSelectedCarsToCookie(w http.ResponseWriter, cars map[int]ExtendedCarModel) error {
	data, err := json.Marshal(cars)
	if err != nil {
		return fmt.Errorf("failed to marshal selected cars to JSON: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	http.SetCookie(w, &http.Cookie{
		Name:     "compare",
		Value:    encoded,
		Expires:  time.Now().Add(24 * time.Hour),
		Path:     "/",
		HttpOnly: true, // Turvallisuussyistä
		SameSite: http.SameSiteLaxMode,
	})
	HandlerStatusChannel <- "Comparison cookie set!"
	return nil
}

// getFiltersFromCookie lukee ja purkaa suodattimet evästeestä.
func getFiltersFromCookie(r *http.Request) (FilterState, error) {
	cookie, err := r.Cookie("active_filters")
	if err != nil {
		if err == http.ErrNoCookie {
			return FilterState{}, nil
		}
		return FilterState{}, fmt.Errorf("error reading filter cookie: %w", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Warning: error decoding filter cookie: %v. Returning empty filters.", err)
		return FilterState{}, nil
	}

	var filters FilterState
	err = json.Unmarshal(decoded, &filters)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Warning: error unmarshalling filter cookie: %v. Returning empty filters.", err)
		return FilterState{}, nil
	}

	// Varmistetaan, että slice-kentät eivät ole nil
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

	HandlerStatusChannel <- fmt.Sprintf("Loaded filters from cookie: %+v", filters)
	return filters, nil
}

// saveFiltersToCookie tallentaa suodatintilan evästeeseen.
func saveFiltersToCookie(w http.ResponseWriter, filters FilterState) error {
	// Varmistetaan, että tyhjät kentät eivät aiheuta ongelmia JSON:ssa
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

	data, err := json.Marshal(filters)
	if err != nil {
		return fmt.Errorf("error marshalling filters to JSON: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	http.SetCookie(w, &http.Cookie{
		Name:     "active_filters",
		Value:    encoded,
		Expires:  time.Now().Add(7 * 24 * time.Hour), // Pidempi voimassaoloaika
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	HandlerStatusChannel <- fmt.Sprintf("Saved filters to cookie: %+v", filters)
	return nil
}

// --- Handler-funktiot ---

// IndexHandler käsittelee etusivun.
// Näyttää suodatetut autot, näkymän vaihtomahdollisuuden ja vertailupalkin.
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	cars, err := fetchData[CarModels](CarsEndpoint)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car models")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	manufacturers, err := fetchData[Manufacturer](ManufacturersEndpoint)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car manufacturers")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	categories, err := fetchData[Category](CategoriesEndpoint)
	if err != nil {
		helpers.RenderErrorPage(w, http.StatusInternalServerError, "Failed to load car types")
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}

	selectedCars, err := getSelectedCarsFromCookie(r)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Warning: could not load comparison cars cookie: %v", err)
		selectedCars = make(map[int]ExtendedCarModel)
	}

	uniqueYears := getUniqueYears(cars)

	// --- Suodattimien käsittely ---
	var currentFilters FilterState
	urlQuery := r.URL.Query()
	hasURLFilters := len(urlQuery) > 0 && (urlQuery.Get("search") != "" ||
		len(urlQuery["manufacturer"]) > 0 ||
		len(urlQuery["category"]) > 0 ||
		len(urlQuery["year"]) > 0 ||
		len(urlQuery["transmission"]) > 0 ||
		len(urlQuery["drivetrain"]) > 0)

	if hasURLFilters {
		HandlerStatusChannel <- "Applying filters from URL parameters"
		search, manus, cats, years, trans, drives, _ := extractFilters(r)
		currentFilters = FilterState{
			Search:        search,
			Manufacturers: manus,
			Categories:    cats,
			Years:         years,
			Transmissions: trans,
			Drivetrains:   drives,
		}
		err = saveFiltersToCookie(w, currentFilters)
		if err != nil {
			HandlerStatusChannel <- fmt.Sprintf("Error saving filters to cookie: %v", err)
		}
	} else {
		HandlerStatusChannel <- "Loading filters from cookie (no URL filters detected)"
		currentFilters, err = getFiltersFromCookie(r)
		if err != nil {
			HandlerStatusChannel <- fmt.Sprintf("Error getting filters from cookie: %v. Using empty filters.", err)
			currentFilters = FilterState{}
		}
	}

	// Näkymätila (grid/list) luetaan aina URL:sta
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "grid"
	}

	// --- Autojen rikastaminen ja suodatus ---
	enhancedCars := make([]ExtendedCarModel, 0, len(cars))
	for _, car := range cars {
		enhancedCars = append(enhancedCars, enrichCar(car, manufacturers, categories, selectedCars))
	}

	filteredCars := filterCars(enhancedCars, currentFilters.Search, currentFilters.Manufacturers, currentFilters.Categories, currentFilters.Years, currentFilters.Transmissions, currentFilters.Drivetrains)

	// --- Templaatin valmistelu ---
	tmpl := template.Must(template.New("index.html").Funcs(template.FuncMap{
		"isFilterSelected": func(filterValues []string, valueToCheck string) bool {
			for _, v := range filterValues {
				if strings.EqualFold(v, valueToCheck) {
					return true
				}
			}
			return false
		},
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
	}).ParseFiles("static/index.html"))

	data := map[string]interface{}{
		"PageData": helpers.PageData{
			Title:      "Cars Viewer",
			Message:    "Discover your perfect ride",
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
			ErrorMsg:   "",
		},
		"Cars":             filteredCars,
		"Manufacturers":    manufacturers,
		"Categories":       categories,
		"SelectedCars":     selectedCars,
		"ViewMode":         view,
		"Years":            uniqueYears,
		"ActiveFilters":    currentFilters,
		"AllTransmissions": []string{"Automatic", "Manual"}, // Kovakoodatut arvot
		//"AllDrivetrains":   []string{"FWD", "RWD", "AWD"},   // Kovakoodatut arvot
		"AllDrivetrains": []string{"Front-Wheel Drive", "Rear-Wheel Drive", "All-Wheel Drive"},
	}

	// --- Templaatin suoritus ---
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to execute template: %v", err), http.StatusInternalServerError)
		HandlerErrorChannel <- http.StatusInternalServerError
		return
	}
}

// ToggleCompareHandler lisää tai poistaa auton vertailulistalta evästeen avulla.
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

	selectedCars, _ := getSelectedCarsFromCookie(r)
	HandlerStatusChannel <- fmt.Sprintf("Before toggle, selected: %v", selectedCars)

	if _, exists := selectedCars[carID]; exists {
		delete(selectedCars, carID)
	} else if action == "add" {
		if len(selectedCars) >= 7 {
			helpers.RenderErrorPage(w, http.StatusBadRequest, "Can only compare up to 7 cars")
			HandlerErrorChannel <- http.StatusBadRequest
			return
		}
		cars, _ := fetchData[CarModels](CarsEndpoint)
		manufacturers, _ := fetchData[Manufacturer](ManufacturersEndpoint)
		categories, _ := fetchData[Category](CategoriesEndpoint)

		for _, car := range cars {
			if car.ID == carID {
				selectedCars[carID] = enrichCar(car, manufacturers, categories, selectedCars)
				break
			}
		}
	}

	saveSelectedCarsToCookie(w, selectedCars)
	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

// ViewCarHandler näyttää yksittäisen auton tiedot.
func ViewCarHandler(w http.ResponseWriter, r *http.Request) {
	carIDStr := r.URL.Query().Get("id")
	carID, err := strconv.Atoi(carIDStr)
	if err != nil {
		http.Error(w, "Invalid car ID", http.StatusBadRequest)
		return
	}

	cars, err := fetchData[CarModels](CarsEndpoint)
	if err != nil {
		http.Error(w, "Failed to fetch car data", http.StatusInternalServerError)
		return
	}

	manufacturers, _ := fetchData[Manufacturer](ManufacturersEndpoint)
	categories, _ := fetchData[Category](CategoriesEndpoint)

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

// ClearCompareHandler tyhjentää vertailulistan evästeen.
func ClearCompareHandler(w http.ResponseWriter, r *http.Request) {
	saveSelectedCarsToCookie(w, make(map[int]ExtendedCarModel))
	HandlerStatusChannel <- "Comparison list cleared"
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// ComparePageHandler näyttää vertailusivun valituista autoista.
func ComparePageHandler(w http.ResponseWriter, r *http.Request) {
	selectedCars, err := getSelectedCarsFromCookie(r)
	if err != nil {
		errorMsg := fmt.Sprintf("Error reading cookie: %v", err)
		helpers.RenderErrorPage(w, http.StatusInternalServerError, errorMsg)
		HandlerStatusChannel <- errorMsg
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("Number of cars selected for comparison: %d", len(selectedCars))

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

// RemoveFilterHandler poistaa yksittäisen suodattimen evästeestä ja ohjaa takaisin.
func RemoveFilterHandler(w http.ResponseWriter, r *http.Request) {
	filterType := r.URL.Query().Get("type")
	filterValue := r.URL.Query().Get("value")

	if filterType == "" {
		http.Error(w, "Missing filter type", http.StatusBadRequest)
		return
	}

	currentFilters, err := getFiltersFromCookie(r)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Error getting filters for removal: %v", err)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	HandlerStatusChannel <- fmt.Sprintf("Attempting to remove filter: type=%s, value=%s", filterType, filterValue)

	switch filterType {
	case "search":
		currentFilters.Search = ""
	case "manufacturer":
		currentFilters.Manufacturers = removeValue(currentFilters.Manufacturers, filterValue)
	case "category":
		currentFilters.Categories = removeValue(currentFilters.Categories, filterValue)
	case "year":
		currentFilters.Years = removeValue(currentFilters.Years, filterValue)
	case "transmission":
		currentFilters.Transmissions = removeValue(currentFilters.Transmissions, filterValue)
	case "drivetrain":
		currentFilters.Drivetrains = removeValue(currentFilters.Drivetrains, filterValue)
	case "all":
		currentFilters = FilterState{}
		HandlerStatusChannel <- "Removing all active filters"
	default:
		http.Error(w, "Invalid filter type", http.StatusBadRequest)
		return
	}

	err = saveFiltersToCookie(w, currentFilters)
	if err != nil {
		HandlerStatusChannel <- fmt.Sprintf("Error saving filters after removal: %v", err)
	}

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

// removeValue poistaa arvon string-slicesta (case-insensitive).
func removeValue(slice []string, valueToRemove string) []string {
	if slice == nil {
		return []string{}
	}
	newSlice := make([]string, 0, len(slice))
	for _, item := range slice {
		if !strings.EqualFold(item, valueToRemove) {
			newSlice = append(newSlice, item)
		}
	}
	return newSlice
}
