package main

// this file will contain the handlers for the backend, which will be used to handle requests from the frontend

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setup() {
	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	}

	templates = template.Must(
		template.New("").Funcs(funcMap).ParseGlob("../frontend/templates/*.html"),
	)
	artistsData, _ = BuildArtistDataSet()
}

func TestStatusCodes(t *testing.T) {
	setup()
	routes := []struct{
		name string
		handler http.HandlerFunc
		code int
	}{
		{"",homeHandler,http.StatusOK},
		{"artist?id=2",artistHandler,http.StatusOK},
		{"search?q=queen&field=name",searchHandler,http.StatusOK},
		{"not-found",renderNotfoundError,http.StatusNotFound},
	}

	for _, v := range routes {
		t.Run(v.name, func(t *testing.T){
			req := httptest.NewRequest("GET", "/"+v.name,nil)
			rec := httptest.NewRecorder()

			v.handler(rec,req)

			if rec.Code != v.code {
				t.Errorf("%s: expected %d, got %d", v.name, v.code, rec.Code)
			}
		})
	}
}

func TestSearchByName(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/search?q=queen&filter=name", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", res.StatusCode)
	}

	body := w.Body.String()

	if !strings.Contains(strings.ToLower(body), "queen") {
		t.Errorf("expected response to contain artist name")
	}
}

func TestSearchByID(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/search?q=1&filter=id", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", res.StatusCode)
	}
}

func TestArtistHandlerValidID(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/artist?id=1", nil)
	w := httptest.NewRecorder()

	artistHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", res.StatusCode)
	}
}

func TestArtistHandlerMissingID(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/artist", nil)
	w := httptest.NewRecorder()

	artistHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", res.StatusCode)
	}
}

func TestArtistHandlerNotFound(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/artist?id=9999", nil)
	w := httptest.NewRecorder()

	artistHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", res.StatusCode)
	}
}

func TestSearchNoResults(t *testing.T) {
	setup()
	req := httptest.NewRequest("GET", "/search?q=unknownartist&filter=name", nil)
	w := httptest.NewRecorder()

	searchHandler(w, req)

	res := w.Result()

	if res.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", res.StatusCode)
	}
}