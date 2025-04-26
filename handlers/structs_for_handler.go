package handlers

// API endpoint constants for accessing the external data source.
const (
	// APIBaseURL defines the base URL for the external API.
	APIBaseURL = "http://localhost:3000/api"	// Note: Using localhost, likely for development/testing purposes.
	CarsEndpoint = "/models"					// CarsEndpoint is the path segment for retrieving car model data.
	ManufacturersEndpoint = "/manufacturers"	// ManufacturersEndpoint is the path segment for retrieving car manufacturer data.
	CategoriesEndpoint = "/categories"			// CategoriesEndpoint is the path segment for retrieving car category data.
	ImagesEndpoint = "/images"					// ImagesEndpoint is the path segment related to car images (usage may vary, e.g., base path).
)

// --- Data Structures (Structs) ---

// CarModels defines the structure of a car model as received from the API.
// It includes basic identification, relationships, and nested specifications.
type CarModels struct {
	ID             int      `json:"id"`             // ID is the unique identifier for the car model.
	Name           string   `json:"name"`           // Name is the commercial name of the car model.
	ManufacturerID int      `json:"manufacturerId"` // ManufacturerID is the foreign key linking to the Manufacturer's ID.
	CategoryID     int      `json:"categoryId"`     // CategoryID is the foreign key linking to the Category's ID.
	Year           int      `json:"year"`           // Year is the manufacturing year of the car model.
	Specifications struct { // Specifications contains technical details about the car.
		Engine       string `json:"engine"`       // Engine describes the engine type or configuration (e.g., "2.0L Turbo I4").
		Horsepower   int    `json:"horsepower"`   // Horsepower is the engine's power output in horsepower.
		Transmission string `json:"transmission"` // Transmission specifies the type of gearbox (e.g., "Automatic", "Manual").
		Drivetrain   string `json:"drivetrain"`   // Drivetrain indicates the driven wheels (e.g., "FWD", "RWD", "AWD").
	} `json:"specifications"` // Maps the nested struct to the "specifications" JSON object.
	Image string `json:"image"` // Image is the filename or relative path of the car's image as provided by the API.
}

// Manufacturer defines the structure for a car manufacturer as received from the API.
// Used to provide human-readable names and details associated with CarModels.
type Manufacturer struct {
	ID           int    `json:"id"`           // ID is the unique identifier for the manufacturer.
	Name         string `json:"name"`         // Name is the official name of the manufacturer.
	Country      string `json:"country"`      // Country is the country of origin for the manufacturer.
	FoundingYear int    `json:"foundingYear"` // FoundingYear is the year the manufacturer was established.
}

// Category defines the structure for a vehicle category (type) as received from the API.
// Examples include SUV, Sedan, Truck, etc.
type Category struct {
	ID   int    `json:"id"`   // ID is the unique identifier for the category.
	Name string `json:"name"` // Name is the descriptive name of the category.
}

// ExtendedCarModel enhances the base CarModels with additional information,
// typically used for display or UI purposes after combining data from multiple sources.
type ExtendedCarModel struct {
	CarModels               // CarModels embeds the base car model data. Fields like ID, Name, Year etc. are directly accessible.
	ManufacturerName string // ManufacturerName provides the human-readable name of the manufacturer (denormalized data).
	CategoryName     string // CategoryName provides the human-readable name of the category (denormalized data).
	IsSelected       bool   // IsSelected indicates whether this car model has been selected by the user (e.g., for comparison).
	ImageURL         string // ImageURL provides the fully constructed, absolute URL to the car's image.
	Country          string // Country is the manufacturer's country of origin (denormalized from Manufacturer).
	FoundingYear     int    // FoundingYear is the manufacturer's founding year (denormalized from Manufacturer).
}

// FilterState holds the currently active filtering criteria applied by the user.
// Used for querying data or representing the state of UI filter controls.
// `omitempty` JSON tags ensure fields are not included in JSON output if they are empty/zero.
type FilterState struct {
	Search        string   `json:"search,omitempty"`        // Search contains the text used for a general keyword search.
	Manufacturers []string `json:"manufacturers,omitempty"` // Manufacturers holds a list of selected manufacturer names (or potentially IDs) for filtering.
	Categories    []string `json:"categories,omitempty"`    // Categories holds a list of selected category names (or potentially IDs) for filtering.
	Years         []string `json:"years,omitempty"`         // Years holds a list of selected manufacturing years (as strings) for filtering.
	Transmissions []string `json:"transmissions,omitempty"` // Transmissions holds a list of selected transmission types for filtering.
	Drivetrains   []string `json:"drivetrains,omitempty"`   // Drivetrains holds a list of selected drivetrain types for filtering.
}
