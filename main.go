package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func HomePage(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/" {
		http.Error(w, "page not found", http.StatusFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "route not found", http.StatusNotFound)
	}
	tmpl.Execute(w, nil)
}

func AsciiArtHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(w, "Ascii handler reached")
	log.Printf("request recieved at %s", req.URL.Path)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HomePage)

	mux.HandleFunc("/ascii-art", AsciiArtHandler)

	fmt.Println("visit http://127.0.0:8000")

	http.ListenAndServe(":8000", mux)
}
