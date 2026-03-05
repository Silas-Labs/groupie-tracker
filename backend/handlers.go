package main

import (
	"fmt"
	"net/http"
	"strings"
)

// home handler - this handler serves the homepage "index.html" and populates it with all artists' data, including their concerts' locations and dates. It uses the templates package to render the HTML template with the provided data.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", artistsData)
	if err != nil {
		renderServerError(w)
	}
}

// search handler - this handler processes the search query and returns the matching artists. It searches through the artists' names and members' names for matches with the query.
func artistHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing ID", http.StatusBadRequest)
		return
	}

	for _, artist := range artistsData {
		if fmt.Sprintf("%d", artist.ID) == id {
			err := templates.ExecuteTemplate(w, "artist.html", artist)
			if err != nil {
				renderServerError(w)
			}
			return
		}
	}

	http.NotFound(w, r)
}