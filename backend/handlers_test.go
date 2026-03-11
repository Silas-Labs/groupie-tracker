package main
// this file will contain the handlers for the backend, which will be used to handle requests from the frontend

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatusCodes(t *testing.T) {
	routes := []struct{
		name string
		handler http.HandlerFunc
		code int
	}{
		{"home",homeHandler,http.StatusOK},
		{"artist-detail",artistHandler,http.StatusOK},
		{"not-found",renderNotfoundError,http.StatusNotFound},
		{"error",renderServerError,http.StatusInternalServerError},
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