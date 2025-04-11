// Global state
const state = {
    cars: [],
    manufacturers: [],
    categories: [],
    filteredCars: [],
    selectedCars: [],
    filters: {
        manufacturer: '',
        category: '',
        year: '',
        transmission: '',
        drivetrain: ''
    },
    searchQuery: '',
    viewMode: 'grid', // 'grid' or 'list'
    userPreferences: {} // For storing user preferences (cookies)
};

// DOM Elements
const elements = {
    carsContainer: document.getElementById('cars-container'),
    manufacturerFilter: document.getElementById('manufacturer-filter'),
    categoryFilter: document.getElementById('category-filter'),
    yearFilter: document.getElementById('year-filter'),
    transmissionFilter: document.getElementById('transmission-filter'),
    drivetrainFilter: document.getElementById('drivetrain-filter'),
    searchInput: document.getElementById('search'),
    searchButton: document.querySelector('.search-button'),
    clearFiltersBtn: document.getElementById('clear-filters'),
    gridViewBtn: document.getElementById('grid-view'),
    listViewBtn: document.getElementById('list-view'),
    comparisonToggle: document.getElementById('comparison-toggle'),
    compareSelectedBtn: document.getElementById('compare-selected'),
    compareCount: document.getElementById('compare-count'),
    comparisonSection: document.getElementById('comparison'),
    closeComparisonBtn: document.getElementById('close-comparison'),
    comparisonTable: document.getElementById('comparison-table'),
    recommendationsSection: document.getElementById('recommendations'),
    recommendationsContainer: document.getElementById('recommendations-container')
};

// API Endpoints
const API = {
    BASE_URL: 'http://localhost:3000/api',
    MODELS: '/models',
    MANUFACTURERS: '/manufacturers',
    CATEGORIES: '/categories',
    IMAGES: '/images'
};

// Function to get image URL
function getImageUrl(carImage) {
    if (!carImage) {
        return '/static/images/placeholder.svg';
    }
    return `${API.BASE_URL}${API.IMAGES}/${carImage}`;
}

// Fetch data from API
async function fetchData(endpoint) {
    try {
        const response = await fetch(`${API.BASE_URL}${endpoint}`);
        if (!response.ok) {
            throw new Error(`Failed to fetch data from ${endpoint}`);
        }
        return await response.json();
    } catch (error) {
        console.error(error);
        return [];
    }
}

// Initialize the application
async function initApp() {
    // Load user preferences from cookies
    loadUserPreferences();
    
    // Show loading state
    elements.carsContainer.innerHTML = '<div class="loading">Loading data...</div>';
    
    // Fetch all data in parallel
    try {
        const [cars, manufacturers, categories] = await Promise.all([
            fetchData(API.MODELS),
            fetchData(API.MANUFACTURERS),
            fetchData(API.CATEGORIES)
        ]);
        
        // Update state
        state.cars = cars;
        state.manufacturers = manufacturers;
        state.categories = categories;
        state.filteredCars = [...cars];
        
        // Initialize UI
        populateFilters();
        renderCars();
        setupEventListeners();
        generateRecommendations();
        
        // Show recommendations if user has preferences
        if (Object.keys(state.userPreferences).length > 0) {
            elements.recommendationsSection.classList.remove('hidden');
        }
    } catch (error) {
        console.error('Error initializing app:', error);
        elements.carsContainer.innerHTML = '<div class="error">Failed to load data. Please try again later.</div>';
    }
}

// Populate filter dropdowns
function populateFilters() {
    // Manufacturers
    state.manufacturers.forEach(manufacturer => {
        const option = document.createElement('option');
        option.value = manufacturer.id;
        option.textContent = manufacturer.name;
        elements.manufacturerFilter.appendChild(option);
    });
    
    // Categories
    state.categories.forEach(category => {
        const option = document.createElement('option');
        option.value = category.id;
        option.textContent = category.name;
        elements.categoryFilter.appendChild(option);
    });
    
    // Years
    const years = [...new Set(state.cars.map(car => car.year))].sort((a, b) => b - a);
    years.forEach(year => {
        const option = document.createElement('option');
        option.value = year;
        option.textContent = year;
        elements.yearFilter.appendChild(option);
    });
    
    // Transmissions
    const transmissions = [...new Set(state.cars.map(car => car.specifications.transmission))];
    transmissions.forEach(transmission => {
        const option = document.createElement('option');
        option.value = transmission;
        option.textContent = transmission;
        elements.transmissionFilter.appendChild(option);
    });
    
    // Drivetrains
    const drivetrains = [...new Set(state.cars.map(car => car.specifications.drivetrain))];
    drivetrains.forEach(drivetrain => {
        const option = document.createElement('option');
        option.value = drivetrain;
        option.textContent = drivetrain;
        elements.drivetrainFilter.appendChild(option);
    });
}

// Render car cards
function renderCars() {
    if (state.filteredCars.length === 0) {
        elements.carsContainer.innerHTML = '<div class="no-results">No cars match your search criteria.</div>';
        return;
    }
    
    elements.carsContainer.innerHTML = '';
    
    state.filteredCars.forEach(car => {
        const manufacturer = state.manufacturers.find(m => m.id === car.manufacturerId);
        const category = state.categories.find(c => c.id === car.categoryId);
        
        const isSelected = state.selectedCars.some(selectedCar => selectedCar.id === car.id);
        
        const carCard = document.createElement('div');
        carCard.className = 'car-card';
        carCard.dataset.id = car.id;
        
        const imageUrl = getImageUrl(car.image);
        
        carCard.innerHTML = `
            <img src="${imageUrl}" alt="${car.name}" class="car-image" onerror="this.src='/static/images/placeholder.svg'">
            <div class="car-details">
                <div class="car-name">${car.name}</div>
                <div class="car-info">${manufacturer ? manufacturer.name : 'Unknown'} • ${category ? category.name : 'Unknown'} • ${car.year}</div>
                <div class="car-specs">
                    <div class="car-spec"><span>Engine:</span> ${car.specifications.engine}</div>
                    <div class="car-spec"><span>HP:</span> ${car.specifications.horsepower}</div>
                    <div class="car-spec"><span>Transmission:</span> ${car.specifications.transmission}</div>
                    <div class="car-spec"><span>Drivetrain:</span> ${car.specifications.drivetrain}</div>
                </div>
                <div class="car-actions">
                    <label class="compare-checkbox">
                        <input type="checkbox" class="compare-car" ${isSelected ? 'checked' : ''}>
                        Compare
                    </label>
                </div>
            </div>
        `;
        
        elements.carsContainer.appendChild(carCard);
        
        // Add event listener to checkbox
        const checkbox = carCard.querySelector('.compare-car');
        checkbox.addEventListener('change', () => {
            if (checkbox.checked) {
                addToComparison(car);
            } else {
                removeFromComparison(car.id);
            }
        });
        
        // Add click event to save preference
        carCard.addEventListener('click', (e) => {
            // Don't trigger if clicking on checkbox
            if (e.target.classList.contains('compare-car') || e.target.closest('.compare-checkbox')) {
                return;
            }
            
            // Save user preference
            saveUserPreference(car);
        });
    });
    
    // Update the view mode
    updateViewMode();
}

// Filter cars based on selected filters
function filterCars() {
    state.filteredCars = state.cars.filter(car => {
        // Manufacturer filter
        if (state.filters.manufacturer && car.manufacturerId != state.filters.manufacturer) {
            return false;
        }
        
        // Category filter
        if (state.filters.category && car.categoryId != state.filters.category) {
            return false;
        }
        
        // Year filter
        if (state.filters.year && car.year != state.filters.year) {
            return false;
        }
        
        // Transmission filter
        if (state.filters.transmission && car.specifications.transmission !== state.filters.transmission) {
            return false;
        }
        
        // Drivetrain filter
        if (state.filters.drivetrain && car.specifications.drivetrain !== state.filters.drivetrain) {
            return false;
        }
        
        // Search query
        if (state.searchQuery) {
            const query = state.searchQuery.toLowerCase();
            const carName = car.name.toLowerCase();
            const manufacturerName = state.manufacturers.find(m => m.id === car.manufacturerId)?.name.toLowerCase() || '';
            
            return carName.includes(query) || manufacturerName.includes(query);
        }
        
        return true;
    });
    
    renderCars();
}

// Add car to comparison
function addToComparison(car) {
    // Limit to 3 cars for comparison
    if (state.selectedCars.length >= 3 && !state.selectedCars.some(c => c.id === car.id)) {
        alert('You can only compare up to 3 cars at a time.');
        // Uncheck the checkbox
        const checkbox = document.querySelector(`.car-card[data-id="${car.id}"] .compare-car`);
        if (checkbox) {
            checkbox.checked = false;
        }
        return;
    }
    
    // Add to selected cars if not already added
    if (!state.selectedCars.some(c => c.id === car.id)) {
        state.selectedCars.push(car);
    }
    
    updateComparisonUI();
}

// Remove car from comparison
function removeFromComparison(carId) {
    state.selectedCars = state.selectedCars.filter(car => car.id !== carId);
    
    // Uncheck the checkbox
    const checkbox = document.querySelector(`.car-card[data-id="${carId}"] .compare-car`);
    if (checkbox) {
        checkbox.checked = false;
    }
    
    updateComparisonUI();
}

// Update comparison UI
function updateComparisonUI() {
    // Update compare button count
    elements.compareCount.textContent = state.selectedCars.length;
    
    // Show/hide comparison toggle
    if (state.selectedCars.length > 0) {
        elements.comparisonToggle.classList.remove('hidden');
    } else {
        elements.comparisonToggle.classList.add('hidden');
        elements.comparisonSection.classList.add('hidden');
    }
    
    // If comparison section is visible, update the table
    if (!elements.comparisonSection.classList.contains('hidden')) {
        renderComparisonTable();
    }
}

// Render comparison table
function renderComparisonTable() {
    // Clear previous table headers except the first one
    const headerRow = elements.comparisonTable.querySelector('thead tr');
    while (headerRow.children.length > 1) {
        headerRow.removeChild(headerRow.lastChild);
    }
    
    // Add car names to header
    state.selectedCars.forEach(car => {
        const th = document.createElement('th');
        th.textContent = car.name;
        headerRow.appendChild(th);
    });
    
    // Clear previous table body
    const tbody = elements.comparisonTable.querySelector('tbody');
    tbody.innerHTML = '';
    
    // Add feature rows
    const features = [
        { name: 'Manufacturer', getValue: car => state.manufacturers.find(m => m.id === car.manufacturerId)?.name || 'Unknown' },
        { name: 'Category', getValue: car => state.categories.find(c => c.id === car.categoryId)?.name || 'Unknown' },
        { name: 'Year', getValue: car => car.year },
        { name: 'Engine', getValue: car => car.specifications.engine },
        { name: 'Horsepower', getValue: car => car.specifications.horsepower },
        { name: 'Transmission', getValue: car => car.specifications.transmission },
        { name: 'Drivetrain', getValue: car => car.specifications.drivetrain }
    ];
    
    features.forEach(feature => {
        const row = document.createElement('tr');
        
        // Feature name
        const featureCell = document.createElement('td');
        featureCell.textContent = feature.name;
        row.appendChild(featureCell);
        
        // Feature values for each car
        state.selectedCars.forEach(car => {
            const valueCell = document.createElement('td');
            valueCell.textContent = feature.getValue(car);
            row.appendChild(valueCell);
        });
        
        tbody.appendChild(row);
    });
}

// Update view mode (grid or list)
function updateViewMode() {
    elements.carsContainer.className = state.viewMode === 'grid' ? 'grid-view' : 'list-view';
    
    // Update active button
    elements.gridViewBtn.classList.toggle('active', state.viewMode === 'grid');
    elements.listViewBtn.classList.toggle('active', state.viewMode === 'list');
}

// Generate recommendations based on user preferences
function generateRecommendations() {
    if (Object.keys(state.userPreferences).length === 0) {
        return;
    }
    
    // Get user preferences
    const preferredManufacturers = [];
    const preferredCategories = [];
    const preferredTransmissions = [];
    const preferredDrivetrains = [];
    
    // Extract preferences from viewed cars
    Object.values(state.userPreferences).forEach(car => {
        if (!preferredManufacturers.includes(car.manufacturerId)) {
            preferredManufacturers.push(car.manufacturerId);
        }
        
        if (!preferredCategories.includes(car.categoryId)) {
            preferredCategories.push(car.categoryId);
        }
        
        if (!preferredTransmissions.includes(car.specifications.transmission)) {
            preferredTransmissions.push(car.specifications.transmission);
        }
        
        if (!preferredDrivetrains.includes(car.specifications.drivetrain)) {
            preferredDrivetrains.push(car.specifications.drivetrain);
        }
    });
    
    // Score each car based on how well it matches user preferences
    const scoredCars = state.cars.map(car => {
        let score = 0;
        
        // Score for manufacturer
        if (preferredManufacturers.includes(car.manufacturerId)) {
            score += 3;
        }
        
        // Score for category
        if (preferredCategories.includes(car.categoryId)) {
            score += 3;
        }
        
        // Score for transmission
        if (preferredTransmissions.includes(car.specifications.transmission)) {
            score += 2;
        }
        
        // Score for drivetrain
        if (preferredDrivetrains.includes(car.specifications.drivetrain)) {
            score += 2;
        }
        
        return { car, score };
    });
    
    // Sort by score (highest first) and exclude cars already in preferences
    const recommendedCars = scoredCars
        .filter(item => !state.userPreferences[item.car.id] && item.score > 0)
        .sort((a, b) => b.score - a.score)
        .slice(0, 4)
        .map(item => item.car);
    
    // Render recommendations
    if (recommendedCars.length > 0) {
        elements.recommendationsContainer.innerHTML = '';
        
        recommendedCars.forEach(car => {
            const manufacturer = state.manufacturers.find(m => m.id === car.manufacturerId);
            const category = state.categories.find(c => c.id === car.categoryId);
            
            const carCard = document.createElement('div');
            carCard.className = 'car-card';
            carCard.dataset.id = car.id;
            
            const imageUrl = getImageUrl(car.image);
            
            carCard.innerHTML = `
                <img src="${imageUrl}" alt="${car.name}" class="car-image" onerror="this.src='/static/images/placeholder.svg'">
                <div class="car-details">
                    <div class="car-name">${car.name}</div>
                    <div class="car-info">${manufacturer ? manufacturer.name : 'Unknown'} • ${category ? category.name : 'Unknown'} • ${car.year}</div>
                    <div class="car-specs">
                        <div class="car-spec"><span>Engine:</span> ${car.specifications.engine}</div>
                        <div class="car-spec"><span>HP:</span> ${car.specifications.horsepower}</div>
                    </div>
                    <div class="car-actions">
                        <button class="button view-car-btn">View Details</button>
                    </div>
                </div>
            `;
            
            elements.recommendationsContainer.appendChild(carCard);
            
            // Add click event to view details
            const viewBtn = carCard.querySelector('.view-car-btn');
            viewBtn.addEventListener('click', () => {
                saveUserPreference(car);
                
                // Filter to show this car
                clearFilters();
                state.filters.manufacturer = car.manufacturerId;
                elements.manufacturerFilter.value = car.manufacturerId;
                filterCars();
                
                // Scroll to car list
                document.getElementById('car-list').scrollIntoView({ behavior: 'smooth' });
            });
        });
        
        elements.recommendationsSection.classList.remove('hidden');
    } else {
        elements.recommendationsSection.classList.add('hidden');
    }
}

// Save user preference (for recommendations)
function saveUserPreference(car) {
    state.userPreferences[car.id] = car;
    saveCookies();
    generateRecommendations();
}

// Load user preferences from cookies
function loadUserPreferences() {
    const preferencesJson = getCookie('userPreferences');
    if (preferencesJson) {
        try {
            state.userPreferences = JSON.parse(preferencesJson);
        } catch (error) {
            console.error('Error parsing user preferences:', error);
            state.userPreferences = {};
        }
    }
}

// Save user preferences to cookies
function saveCookies() {
    setCookie('userPreferences', JSON.stringify(state.userPreferences), 30); // 30 days expiration
}

// Set cookie helper
function setCookie(name, value, days) {
    const date = new Date();
    date.setTime(date.getTime() + (days * 24 * 60 * 60 * 1000));
    const expires = `expires=${date.toUTCString()}`;
    document.cookie = `${name}=${encodeURIComponent(value)};${expires};path=/`;
}

// Get cookie helper
function getCookie(name) {
    const cookieName = `${name}=`;
    const cookies = document.cookie.split(';');
    for (let i = 0; i < cookies.length; i++) {
        let cookie = cookies[i].trim();
        if (cookie.indexOf(cookieName) === 0) {
            return decodeURIComponent(cookie.substring(cookieName.length, cookie.length));
        }
    }
    return null;
}

// Clear all filters
function clearFilters() {
    // Reset filter values
    elements.manufacturerFilter.value = '';
    elements.categoryFilter.value = '';
    elements.yearFilter.value = '';
    elements.transmissionFilter.value = '';
    elements.drivetrainFilter.value = '';
    elements.searchInput.value = '';
    
    // Reset state filters
    state.filters = {
        manufacturer: '',
        category: '',
        year: '',
        transmission: '',
        drivetrain: ''
    };
    state.searchQuery = '';
    
    // Re-render cars
    state.filteredCars = [...state.cars];
    renderCars();
    
    // Scroll to car list if necessary
    document.getElementById('car-list').scrollIntoView({ behavior: 'smooth' });
}

// Setup event listeners
function setupEventListeners() {
    // Filter change events
    elements.manufacturerFilter.addEventListener('change', (e) => {
        state.filters.manufacturer = e.target.value;
        filterCars();
    });
    
    elements.categoryFilter.addEventListener('change', (e) => {
        state.filters.category = e.target.value;
        filterCars();
    });
    
    elements.yearFilter.addEventListener('change', (e) => {
        state.filters.year = e.target.value;
        filterCars();
    });
    
    elements.transmissionFilter.addEventListener('change', (e) => {
        state.filters.transmission = e.target.value;
        filterCars();
    });
    
    elements.drivetrainFilter.addEventListener('change', (e) => {
        state.filters.drivetrain = e.target.value;
        filterCars();
    });
    
    // Search input events
    elements.searchInput.addEventListener('input', (e) => {
        state.searchQuery = e.target.value;
        filterCars();
    });
    
    // Search button click
    elements.searchButton.addEventListener('click', () => {
        state.searchQuery = elements.searchInput.value;
        filterCars();
        // Scroll to car list section
        document.getElementById('car-list').scrollIntoView({ behavior: 'smooth' });
    });
    
    // Search input enter key
    elements.searchInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            state.searchQuery = elements.searchInput.value;
            filterCars();
            // Scroll to car list section
            document.getElementById('car-list').scrollIntoView({ behavior: 'smooth' });
        }
    });
    
    // Clear filters button
    elements.clearFiltersBtn.addEventListener('click', () => {
        clearFilters();
        // Also clear the search input in the hero section
        elements.searchInput.value = '';
    });
    
    // View mode buttons
    elements.gridViewBtn.addEventListener('click', () => {
        state.viewMode = 'grid';
        updateViewMode();
    });
    
    elements.listViewBtn.addEventListener('click', () => {
        state.viewMode = 'list';
        updateViewMode();
    });
    
    // Compare selected button
    elements.compareSelectedBtn.addEventListener('click', () => {
        if (state.selectedCars.length > 0) {
            elements.comparisonSection.classList.remove('hidden');
            renderComparisonTable();
            elements.comparisonSection.scrollIntoView({ behavior: 'smooth' });
        }
    });
    
    // Close comparison button
    elements.closeComparisonBtn.addEventListener('click', () => {
        elements.comparisonSection.classList.add('hidden');
    });
}

// Initialize the app when DOM is loaded
document.addEventListener('DOMContentLoaded', initApp);