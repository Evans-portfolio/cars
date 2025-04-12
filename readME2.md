# Cars Viewer

A modern web application for exploring and comparing car models with advanced filtering, comparison features, and personalized recommendations.

## Overview

Cars Viewer is a full-stack web application that displays information about different car models, their specifications, manufacturers, and categories. It provides a user-friendly interface with multiple features to help users find and compare cars based on their preferences.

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
- HTML5, CSS3, and JavaScript (ES6+)
- Responsive design with CSS Grid and Flexbox
- Font Awesome icons

### Backend
- Go server (main application)
- Node.js API server (car data)
- Express.js framework for API routes
- Concurrent processing with Go routines

### Data Storage
- JSON data store for car information
- Browser cookies for user preferences

## Project Structure

```
cars/
├── main.go                # Main Go application
├── processor.go           # Concurrent processing with Go routines
├── handlers/              # HTTP request handlers
│   ├── handlers.go
│   └── routes.go
├── helpers/               # Utility functions
│   ├── color_coding.go
│   ├── functions.go
│   └── structs.go
├── static/                # Frontend assets
│   ├── index.html
│   ├── style.css
│   ├── main.js
│   └── images/
│       └── placeholder.svg
└── api/                   # Car data API
    ├── main.js
    ├── data.json
    ├── Makefile
    └── imaged/            # Car images
```

## Installation & Setup

### Prerequisites
- Go 1.24 or later
- Node.js and npm

### Steps

1. Clone the repository:
   ```bash
   git clone https://gitea.koodsisu.fi/evanschepkwony1/cars.git
   cd cars
   ```

2. Install API dependencies:
   ```bash
   cd api
   npm install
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

## Usage

### Browsing Cars
- When you first load the application, you'll see a grid of car cards
- Each card displays the car's image, name, manufacturer, category, and specifications
- Click the "List" button to switch to list view

### Filtering Cars
- Use the filter options at the top of the page to narrow down the car selection
- You can filter by manufacturer, category, year, transmission, and drivetrain
- Use the search box to find specific car models
- Click "Clear Filters" to reset all filters

### Comparing Cars
- Check the "Compare" checkbox on any car card you want to compare
- You can select up to three cars for comparison
- Click the "Compare Selected" button that appears at the bottom-right of the screen
- A detailed comparison table will be displayed
- Click "Close Comparison" to return to the car list

### Personalized Recommendations
- As you browse and interact with car cards, your preferences are saved
- The system will generate recommendations based on your preferences
- Recommendations appear in the "Recommended for You" section below the car list
- Click "View Details" on a recommendation to see more information about that car

## Development

### Starting the API Server Manually

If needed, you can start the API server separately:

```bash
cd api
npm start
```

The API will be available at [http://localhost:3000/api](http://localhost:3000/api).

### Modifying the Frontend

To modify the frontend:

1. Edit files in the `static/` directory:
   - `index.html` - HTML structure
   - `style.css` - Styling
   - `main.js` - JavaScript functionality

2. Refresh the browser to see your changes

### Changing the API

To modify the API:

1. Edit files in the `api/` directory:
   - `main.js` - API routes and server
   - `data.json` - Car data

2. Restart the API server to apply changes

## License

[License information here]

## Acknowledgments

- Car data provided by [source]
- Icons by Font Awesome