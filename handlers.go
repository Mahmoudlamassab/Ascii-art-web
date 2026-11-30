package main

import (
	"ascii-art-web/ascii"
	"bytes"
	"errors"
	"log"
	"net/http"
)

func render(w http.ResponseWriter, status int, data PageData) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, "500 - Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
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
		switch {
		case errors.Is(err, ascii.ErrInvalidBanner), errors.Is(err, ascii.ErrInvalidInput):
			render(w, http.StatusBadRequest, PageData{})
		default:
			log.Printf("generate error: %v", err)
			render(w, http.StatusInternalServerError, PageData{})
		}
		return
	}

	render(w, http.StatusOK, PageData{InputText: inputText, Banner: banner, ASCIIResult: art})
}
