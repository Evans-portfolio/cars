# Cars Viewer

A modern, server-rendered web application for exploring and comparing car models with advanced filtering, comparison features, and personalized recommendations.

## Overview

Cars Viewer is a full-stack web application that displays information about different car models, their specifications, manufacturers, and categories. It provides a user-friendly interface with multiple features to help users find and compare cars based on their preferences. The application is built with Go on the backend and uses minimal JavaScript on the frontend.

## Features

- **Car Browsing**: View a comprehensive collection of car models with images and detailed specifications
- **Advanced Filtering**: Filter cars by manufacturer, category, year, transmission type, and drivetrain
- **Search Functionality**: Search for specific car models or manufacturers
- **View Modes**: Toggle between grid and list views
- **Car Comparison**: Select and compare up to three cars side-by-side
- **Personalized Recommendations**: Receive car recommendations based on your browsing history and preferences
- **Responsive Design**: Enjoy a consistent experience across different devices and screen sizes

## Tech Stack

### Frontend
- HTML5 with Go templating
- CSS3 for styling
- Minimal JavaScript for user interactions
- Font Awesome icons for UI elements

### Backend
- Go server for the main application
- HTML templates for server-side rendering
- Node.js/Express for the Cars API service
- Caching for improved performance

### Data Storage
- JSON data for car information
- Cookies for user preferences

## Project Structure

```
cars/
├── main.go                # Main application entry point
├── processor.go           # Concurrent processing with go routines
├── handlers/              # HTTP request handlers
│   ├── handlers.go        # Core request handlers & data processing
│   └── routes.go          # HTTP route definitions
├── helpers/               # Utility functions
│   ├── color_coding.go    # Terminal color helpers
│   ├── functions.go       # Utility functions
│   └── structs.go         # Data models/structs
├── static/                # Frontend assets
│   ├── index.html         # Main HTML template
│   ├── style.css          # Stylesheet
│   └── images/            # Image assets
│       └── placeholder.svg # Default image for missing car photos
└── api/                   # Car data API service
    ├── main.js            # API server
    ├── data.json          # Car database
    ├── Makefile           # Build and run scripts
    └── imaged/            # Car images
```

## Installation & Setup

### Prerequisites
- Go 1.24 or later
- Node.js and npm

### Installation Steps

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd cars
   ```

2. Install API dependencies:
   ```bash
   cd api
   npm install cors
   cd ..
   ```

3. Start the application:
   ```bash
   go run *.go
   ```
   
   This command will:
   - Start the Go web server on port 8080
   - Automatically start the API server on port 3000

4. Access the application:
   - Frontend: [http://localhost:8080](http://localhost:8080)
   - API: [http://localhost:3000/api](http://localhost:3000/api)

## Usage Guide

### Browsing Cars
- When you first load the application, you'll see a hero section with a search bar
- Below that, you'll find a grid of car cards displaying car images and information
- Each card shows the car's image, name, manufacturer, category, year, and specifications
- Use the view buttons to switch between grid and list layouts

### Searching & Filtering
- Use the large search bar at the top to search for car models or manufacturers
- Use the filter options in the Filters section to narrow down results by:
  - Manufacturer
  - Category (car type)
  - Year
  - Transmission
  - Drivetrain
- Filters are applied instantly upon selection
- Click "Clear Filters" to reset all filters

### Comparing Cars
- Check the "Compare" checkbox on any car card to add it to comparison
- You can select up to 3 cars for comparison
- Once you've selected cars, click the "Compare Selected" button that appears
- A detailed comparison table will display all selected cars side-by-side
- Click "Close Comparison" to return to the car list

### Personalized Recommendations
- As you browse and click "View Details" on cars, the system tracks your preferences
- Based on your viewing history, you'll receive personalized car recommendations
- Recommendations appear in a "Recommended for You" section
- These suggestions match your preferred manufacturers, categories, and specifications

## Technical Implementation

### Server-Side Rendering
- The application uses Go's templating system for server-side rendering
- All data is fetched and processed on the server
- This approach minimizes client-side JavaScript and improves performance

### Minimal JavaScript
- The frontend uses only a small amount of JavaScript for essential interactivity
- Most functionality is implemented through form submissions and page reloads
- This approach ensures compatibility with environments where JavaScript is limited

### Data Flow
1. The Go server fetches car data from the API
2. The server processes filter parameters from requests
3. Filtered data is rendered into HTML using Go templates
4. User interactions trigger form submissions to update the view

### User Preferences
- User car viewing preferences are stored in cookies
- These preferences are used to generate personalized recommendations
- The recommendation algorithm weighs various car attributes based on user history

## Collaborators

- Jukka Maaninka
- Evans Chepkwony

## Image Credits

The hero image used on the front page is sourced from Unsplash:
- Photo by Olav Tvedt
- URL: https://images.unsplash.com/photo-1492144534655-ae79c964c9d7
- License: Unsplash License (Free to use for commercial and non-commercial purposes)