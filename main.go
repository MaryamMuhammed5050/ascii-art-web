package main

import (
	"fmt"
	"net/http"
)

func homePage(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "welcome to my server")
}

func asciiPage(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "welcome to my ascii page")
}

func main() {
	http.HandleFunc("/home", homePage)
	http.HandleFunc("/ascii-art", asciiPage)

	fmt.Println("server running at port 8080")
	http.ListenAndServe(":8080", nil)
}
