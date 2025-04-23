package helpers

type PageData struct {
	Title   		string
	Message 		string
	StatusCode 		int
	StatusText 		string
	ErrorMsg 		string

}

// Example of creating an instance with initial values (optional)
var DefaultPageData = PageData{
	Title:   "Cars viewer",
	Message: "Discover your perfect ride",
	StatusCode: 200,
	StatusText: "",
	ErrorMsg: "",
}

