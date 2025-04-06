package helpers

type PageData struct {
	Title   		string
	StatusCode 		int
	StatusText 		string
	ErrorMsg 		string

}

// Example of creating an instance with initial values (optional)
var DefaultPageData = PageData{
	Title:   "Cars viewer",
	StatusCode: 200,
	StatusText: "",
	ErrorMsg: "",
}