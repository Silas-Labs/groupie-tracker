package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var templates *template.Template
var artistsData []ArtistData

func main() {
	var Err error

	artistsData, Err = BuildArtistDataSet()
	if Err != nil {
		log.Fatal(Err)
	}

	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	}

	templates = template.Must(
		template.New("").Funcs(funcMap).ParseGlob("frontend/templates/*.html"),
	)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("frontend/static"))))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/artist", artistHandler)
	http.HandleFunc("/search", searchHandler)

   //start server on :3000
  fmt.Println("server running on http://localhost:3000")
  err := http.ListenAndServe(":3000", nil)
  if err != nil {
	log.Fatal(err)
  }
}