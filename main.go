package main

import (
	"html/template"
	"log"
	"net/http"

	"ascii-art-web/ascii"
)

type PageData struct {
	InputText   string
	Banner      string
	ASCIIResult string
	Error       string
}
//tmpl is a pointer to template (holds the memory adress of it).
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

func render(w http.ResponseWriter, status int, data PageData) {
	w.WriteHeader(status)
   //the template recieves the data and produces the HTML
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("template error: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	//A. VALIDATE URL
	if r.URL.Path != "/" {
		http.Error(w, "404 - Page Not Found", http.StatusNotFound)
		return
	}
    //B. HTTP METHOD VALIDATION
	if r.Method != http.MethodGet {
		http.Error(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	//SEND A SUCCESSFUL HTTP RESPONSE AND PROVIDE AN EMPTY PAGEDATA
	render(w, http.StatusOK, PageData{})
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	//A. METHOD VALIDATION
	if r.Method != http.MethodPost {
		http.Error(w, "405 - Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
    //B. SETS A LIMIT TO THE REQUEST BODY
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
 	//C. EXRACT FORM VALUES
	inputText := r.PostFormValue("text")
	banner := r.PostFormValue("banner")
    //D. INPUT VALIDATION
	if inputText == "" {
		render(w, http.StatusBadRequest, PageData{Error: "400 - Text input cannot be empty."})
		return
	}
   //GENERATE ASCII ART
	art, err := ascii.GenerateASCIIArt(inputText, banner)
	if err != nil {
		log.Printf("generate error: %v", err)
		render(w, http.StatusBadRequest, PageData{
			InputText: inputText,
			Banner:    banner,
			Error:     "400 - Bad Request: invalid text or banner.",
		})
		return
	}

	render(w, http.StatusOK, PageData{InputText: inputText, Banner: banner, ASCIIResult: art})
}
