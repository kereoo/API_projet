package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServeIndexServesCatalogueRoute(t *testing.T) {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/catalogue", nil)

	serveIndex(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("catalogue route status = %d, want %d", response.Code, http.StatusOK)
	}
}
