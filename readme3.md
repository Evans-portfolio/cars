# 🚗 Cars Viewer
A modern, server-rendered web application for exploring and comparing car models with advanced filtering, comparison features, and personalized recommendations.

---

## 📋 Overview
Cars Viewer is a full-stack web application that displays information about different car models, their specifications, manufacturers, and categories.
It offers a user-friendly interface to browse, search, filter, and compare cars based on user preferences.

- Backend: Go

- Frontend: Server-rendered HTML & CSS

---

## ✨ Features
- **Car Browsing:** Explore a wide collection of car models with detailed specifications and images.

- **Advanced Filtering:** Filter by manufacturer, category, year, transmission type, and drivetrain.

- **Search Functionality:** Search car models or manufacturers easily.

- **View Modes: Toggle** between grid and list views.

- **Car Comparison:** Select and compare up to seven cars side-by-side.

- **Responsive Design:** Optimized for all devices and screen sizes.

---

## 🛠 Tech Stack
### 🖥 Frontend
- HTML5 + Go Templates
- CSS3
- Font Awesome for UI icons

### 🖧 Backend
- Go server (HTTP server and server-side rendering)
- Node.js + Express (for API service)

### 💾 Data Storage
- JSON files (car data)
- Cookies (filters)

---

## 📁 Project Structure
```
cars/
├── main.go                    # Main application entry point
├── processor.go               # Concurrent processing with goroutines
├── routes.go                  # HTTP route definitions
├── go.mod                     # Go module file
│
├── handlers/                  # HTTP request handlers
│   ├── handlers.go            # Core request handlers & data processing
│   ├── cookies.go             # Cookie handling functions
│   ├── help_functions.go      # Helper functions for handlers
│   └── structs_for_handler.go # Structs and constants for handlers
│
├── helpers/                   # Utility functions
│   ├── color_coding.go        # Terminal color helpers
│   ├── functions.go           # Utility functions
│   └── structs.go             # Data models and structs
│
├── static/                    # Frontend assets
│   ├── index.html             # Home page template
│   ├── error.html             # Error page template
│   ├── compare.html           # Car comparison page
│   ├── car-detail.html        # Individual car details
│   ├── style.css              # Stylesheet
│   └── images/
│       └── placeholder.svg    # Default image for missing photos
│
└── api/                       # Car data API service
    ├── main.js                # API server
    ├── data.json              # Car database
    ├── Makefile               # Build scripts
    └── imaged/                # Car images
```
---

## 📦 Installation & Setup
### 📥 Prerequisites
Go (version 1.24+ recommended)
➔ Install from Go's official site ( https://go.dev/ )
➔ Note: If using older Go versions (<1.24), update the cars/go.mod to match your Go version (command to check):

```
go version
```

Node.js and npm
➔ Install from Node.js official site ( https://nodejs.org )

---

### 🚀 Installation Steps
**1️⃣ Clone the repository:**

```
git clone <repository-url>
cd cars
```

**2️⃣ Install API dependencies:**


```
cd api
make build
cd ..
```

**3️⃣ Start the application:**
```
go run *.go
```
- Go server will run on port 8080

- API server will run on port 3000

***Optional:*** Run the app on a custom port:
```
go run main.go -port=8082
```

**4️⃣ Additional commands:**

Show help or view README in terminal:

```
go run *.go -help
go run *.go -readme
```

**5️⃣ Access the app:**

- Frontend ➔ http://localhost:8080 (remember to change port if you chosen custom port!)

- API ➔ http://localhost:3000/api

---

## 🎯 Usage Guide
### 🔎 Browsing Cars
- Landing page features a search bar and a grid of car cards.
- Each card displays:
    - Image
    - Name
    - Manufacturer
    - Category
    - Year
    - Specifications
- Switch between grid and list layouts.

### 🎛 Searching & Filtering
- Search for car models or manufacturers using the top search bar.
- Apply filters by:
    - Manufacturer
    - Category
    - Year
    - Transmission
    - Drivetrain
- Instant filter application.
- Reset all filters by clicking "Clear Filters".

### ⚖️ Comparing Cars
- Select up to 7 cars for comparison.
- Click "Add to compare" on a car card.
- Selected cars appear at the top.
- Press "Compare Cars" to view detailed side-by-side comparison.
- Return to browsing with "Back to browse".

---

## ⚙️ Technical Details
### 🌐 Server-Side Rendering
- Dynamic HTML pages generated using Go templates.
- All data processing happens server-side for faster, SEO-friendly pages.

### 🔄 Data Flow
1️⃣ Go server fetches car data from the API.
2️⃣ Filter parameters are processed server-side.
3️⃣ Rendered HTML is sent to the client.
4️⃣ User actions trigger new server-side renders.

---

👥 Collaborators
- Evans Chepkwony
- Jukka Maaninka

---

📸 Image Credits
Hero Image:
Photo by Olav Tvedt
License: Unsplash License (Free for commercial and non-commercial use)

---

## Version history:

- 1.0
    - Initial publish.