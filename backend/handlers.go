package main

import (
	//"fmt"
	"strconv"
	"net/http"
)

// home handler - this handler serves the homepage "index.html" and populates it with all artists' data, including their concerts' locations and dates. It uses the templates package to render the HTML template with the provided data.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", artistsData)
	if err != nil {
		renderServerError(w)
	}
}

// search handler - this handler processes the search query and returns the matching artists. It searches through the artists' names and members' names for matches with the query.
func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	artistID, err := strconv.Atoi(id)
			if err != nil {
					http.Error(w, "Invalid ID", http.StatusBadRequest)
	return
		}

	for _, artist := range artistsData {
			if artist.Id == artistID {//fmt.Sprintf("%d", artist.Id) == id { 
			err := templates.ExecuteTemplate(w, "artist.html", artist)
			if err != nil {
				renderServerError(w)
			}
			return
		}
	}

	//http.NotFound(w, r)
	renderNotFoundError(w)
}

// error handlers - these handlers render custom error pages for 500 Internal Server Error and 404 Not Found errors. They use the templates package to render the appropriate HTML template for each error type.
func renderServerError(w http.ResponseWriter) {
	w.WriteHeader(http.StatusInternalServerError)
	err := templates.ExecuteTemplate(w, "500.html", nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func renderNotFoundError(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
	err := templates.ExecuteTemplate(w, "404.html", nil)
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
	}
}
