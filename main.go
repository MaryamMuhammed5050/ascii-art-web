package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

// type pageData struct {
// 	Title string
// }

func HomePage(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/home" {
		http.Error(w, "route not found", http.StatusNotFound)
		return
	}
	templ, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}
	templ.Execute(w, nil)

}

func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	tml, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	text := r.FormValue("text")
	banner := r.FormValue("banner") 

	loaded, err := LoadBanner(banner)
	if err != nil {
		http.Error(w, "error loading banner", http.StatusNotFound)
		return
	}

	output := GenerateInput(text, loaded)

	//w.Write([]byte{output})
	data := map[string]string{
		"Result": output,
	}

	tml.Execute(w, data)
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/home", HomePage)
	mux.HandleFunc("/ascii-art", AsciiArtHandler)
	fmt.Println("server running on port 8000")

	err := http.ListenAndServe(":8000", mux)
	if err != nil {
		log.Fatal(err)
	}
}
