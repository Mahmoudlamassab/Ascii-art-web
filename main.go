package main

import (
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	InputText   string
	Banner      string
	ASCIIResult string
	Error       string
}

// tmpl is a pointer to template (holds the memory adress of it).
var tmpl *template.Template

func main() {
	//A. lOAD THE TEMPLATE
	var err error
	//template.ParseFiles returns pointer to a template object
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("Critical error parsing template: %v", err)
	}
	//B. REGISTERING THE ROUTES
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)
	//C. STARTING THE SERVER
	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
