# Cars-viewer
---
Description here

---

## 📥  Prerequisites
Go 1.24 or later installed on your machine.
**Go Programming Language** – Install from [Go's official site](https://go.dev/).

Note! If you're running Go version < 1.24 you need to modify two of the go.mod files in this application:

  ```
  cars/go.mod
  ```

  And change the version number to your system Go version number.
  You can find your system version number by typing this command:
  ```
  go version
  ```



## 🛠️  Installation

### 1️⃣  Clone the repository or download the source code:
   ```bash
   git clone https://gitea.koodsisu.fi/evanschepkwony1/cars
   cd cars
   ```

### 2️⃣  Starting the webserver

 - The webserver will using as default port 8080. Run the webserver by this command:
   ```bash
   go run *.go
   ```

 - If you want to use differen port you can define it with this command (replace 8082 with your desired port number):
   ```bash
   go run main.go -port=8082
   ```

 - Showing help and this readme.md in terminal you can use followin commands:
   ```bash
   go run *.go -help
   go run *.go -readme
   ```

### 3️⃣  Open your web browser at 
   ```bash
   http://localhost:8080/
   ```
   - Remember to change 8080 default port to your choice if you changed it.

### 4️⃣  Shutdown webserver by pressing in terminal CTRL + C



---

## 📁  Project Structure

```
cars/
├── api/ < 
|   ├── ... consist all the provided API resources. 
├── handlers/
|   ├── handlers.go <- API endpoint handlers
|   ├── routes.go <- API route definitions
├── helpers/
|   ├── color_coding.go <- Terminal color helpers
|   ├── functions.go <- Utility functions
|   ├── structs.go <- Data models/structs
├── static/
|   ├── index.html <- Main HTML page
|   ├── style.css <- Stylesheet
|   ├── main.js <- Frontend JavaScript
|   ├── images/ <- Image assets
├── go.mod <- Go module definition
├── main.go <- Main application entry point
├── processor.go <- Concurrent processing with go routines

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