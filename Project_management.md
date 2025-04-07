Project management

---

You'll create a website that showcases information about different car models, their specifications, manufacturers, and more.

## **The situation**

You're tasked with developing a user-friendly website that interacts with a provided Cars API resource. This API contains data about car models, manufacturers, and categories. Your website will:

- Fetch and display information from different API endpoints.
- Present the information in a user-friendly format, such as tables, cards, or graphs.
- Implement a feature that involves client-server interaction, triggered by user action.

---

# Frontend requirements

- Presents list of cars. (Tables, Cards or graphs…)
    - Loads cars from API right away when user lands on the page.
- Styled with CSS
- Modern
- Advanced filtering
    - Implement advanced filtering and search options for users to easily find specific car models or manufacturers.
        - Manufacturers
        - Model
        - Year
        - Type (sedan, coupe, suv..)
        - Year
        - Transmission
        - Drivetrain
- Comparison
    - Allow users to compare different car models side-by-side, highlighting their key features and specifications.
- Personalized recommendations
    - Create personalized recommendations for users based on their preferences or past interactions with the website. This should done with cookies?

---

## Backend requirements

The event system runs as asynchronous (usage of go routines and channels).

- Webserver
    - main.go
        - Loads and start the webserver.
        - Multiplexer
    - functions or helpers (folder)
        - Consist functions that handle different things of the webserver.
        - API data handling
    - template (folder)
        - Includes html templates.
    - static (folder)
        - static images of webpage
        - css files
    - API (folder)
        - Consist files of API resource
        - Runs as own server at port 3000