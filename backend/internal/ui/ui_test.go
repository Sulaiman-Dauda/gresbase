package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestSPAHandler(t *testing.T) {
	handler := spaHandler(http.FS(fstest.MapFS{
		"index.html":                   {Data: []byte("home")},
		"collections.html":             {Data: []byte("collections page")},
		"collections/__next._tree.txt": {Data: []byte("route data")},
		"_next/static/app.js":          {Data: []byte("script")},
	}))

	tests := []struct {
		name string
		path string
		code int
		body string
	}{
		{"root", "/", http.StatusOK, "home"},
		{"page with a folder of the same name", "/collections", http.StatusOK, "collections page"},
		{"same page with a trailing slash", "/collections/", http.StatusOK, "collections page"},
		{"route data inside the folder", "/collections/__next._tree.txt", http.StatusOK, "route data"},
		{"static asset", "/_next/static/app.js", http.StatusOK, "script"},
		{"folder without a page", "/_next/static", http.StatusOK, "home"},
		{"unknown route", "/nope", http.StatusOK, "home"},
		{"missing asset", "/missing.js", http.StatusNotFound, "404 page not found\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.code || rec.Body.String() != tt.body {
				t.Errorf("GET %s = %d %q, want %d %q", tt.path, rec.Code, rec.Body.String(), tt.code, tt.body)
			}
		})
	}
}
