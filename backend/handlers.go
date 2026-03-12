package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// home handler - this handler serves the homepage "index.html" and populates it with all artists' data, including their concerts' locations and dates. It uses the templates package to render the HTML template with the provided data.

// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path == "/"{
// 	err := templates.ExecuteTemplate(w, "index.html", artistsData)
// 	if err != nil {
// 		renderServerError(w,r)
// 	}
// } else {
// 	renderNotfoundError(w,r)
// }
// }


func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderNotfoundError(w, r)
		return
	}

	// pagination setup
	pageSize := 6
	pageStr := r.URL.Query().Get("page")

	page := 1
	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil && p > 0 {
			page = p
		}
	}

	start := (page - 1) * pageSize
	end := start + pageSize

	if start > len(artistsData) {
		start = len(artistsData)
	}

	if end > len(artistsData) {
		end = len(artistsData)
	}

	totalPages := (len(artistsData) + pageSize - 1) / pageSize

	data := PaginationData{
		Artists:     artistsData[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
	}

	err := templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		renderServerError(w, r)
	}
}

// search handler - this handler processes the search query and returns the matching artists. It searches through the artists' names and members' names for matches with the query.
func searchHandler(w http.ResponseWriter, r *http.Request) {
	//get url query params
	query := r.URL.Query().Get("q")
	field := r.URL.Query().Get("filter")
	artist := []ArtistData{}
	
	switch field {

	case "id":
		id, err := strconv.Atoi(query)
		if err == nil {
			for _, v := range artistsData {
				if v.Artist.ID == id {
					artist = append(artist, v)
				}
			}
		}

	case "name":
		for _, v := range artistsData {
			if strings.Contains(strings.ToLower(v.Artist.Name), strings.ToLower(query)) {
				artist = append(artist, v)
			}
		}

	case "year":
		year, err := strconv.Atoi(query)
		if err == nil {
			for _, v := range artistsData {
				if v.Artist.CreationDate == year {
					artist = append(artist, v)
				}
			}
		}

	case "location":
			for _, v := range artistsData {
				for _,w := range v.Concerts{
					if strings.Contains(strings.ToLower(w.Location), strings.ToLower(query)) {
						artist = append(artist, v)
						break
					}
				}
			}
	}

	err := templates.ExecuteTemplate(w, "index.html", artist)
		if err != nil {
			renderServerError(w,r)
		}
}


//artist handler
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
				renderServerError(w,r)
			}
			return
		}
	}

	renderNotfoundError(w,r)
}

// error handlers - these handlers render custom error pages for 500 Internal Server Error and 404 Not Found errors. They use the templates package to render the appropriate HTML template for each error type.
func renderServerError(w http.ResponseWriter,r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	err := templates.ExecuteTemplate(w, "500.html", nil)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func renderNotfoundError(w http.ResponseWriter,r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	err := templates.ExecuteTemplate(w, "404.html", nil)
	if err != nil {
		http.Error(w, "Page Not Found", http.StatusNotFound)
	}
}
