package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestKitsuAnimeProxyForwardsPathQueryAndResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/edge/anime/123" {
			t.Errorf("upstream path = %q, want %q", r.URL.Path, "/api/edge/anime/123")
		}
		if r.URL.Query().Get("include") != "genres" {
			t.Errorf("upstream include query = %q, want genres", r.URL.Query().Get("include"))
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL + "/api/edge/anime")
	if err != nil {
		t.Fatal(err)
	}
	handler := newKitsuAnimeProxy(target, upstream.Client())
	request := httptest.NewRequest(http.MethodGet, "/api/anime/123?include=genres", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusAccepted)
	}
	if response.Header().Get("Content-Type") != "application/vnd.api+json" {
		t.Fatalf("content type = %q", response.Header().Get("Content-Type"))
	}
	if response.Body.String() != `{"data":[]}` {
		t.Fatalf("body = %q", response.Body.String())
	}
}

func TestKitsuAnimeProxyRejectsUnsupportedPathsAndMethods(t *testing.T) {
	handler := newKitsuAnimeProxy(&url.URL{}, http.DefaultClient)

	pathResponse := httptest.NewRecorder()
	handler.ServeHTTP(pathResponse, httptest.NewRequest(http.MethodGet, "/api/anime/123/extra", nil))
	if pathResponse.Code != http.StatusNotFound {
		t.Fatalf("unsupported path status = %d, want %d", pathResponse.Code, http.StatusNotFound)
	}

	methodResponse := httptest.NewRecorder()
	handler.ServeHTTP(methodResponse, httptest.NewRequest(http.MethodPost, "/api/anime", nil))
	if methodResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method status = %d, want %d", methodResponse.Code, http.StatusMethodNotAllowed)
	}
}

func TestKitsuGenresProxyForwardsQueryAndResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/edge/genres" {
			t.Errorf("upstream path = %q, want %q", r.URL.Path, "/api/edge/genres")
		}
		if r.URL.Query().Get("page[limit]") != "100" {
			t.Errorf("upstream page limit = %q, want 100", r.URL.Query().Get("page[limit]"))
		}
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL + "/api/edge/genres")
	if err != nil {
		t.Fatal(err)
	}
	handler := newKitsuGenresProxy(target, upstream.Client())
	request := httptest.NewRequest(http.MethodGet, "/api/genres?page[limit]=100", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Body.String() != `{"data":[]}` {
		t.Fatalf("body = %q, want %q", response.Body.String(), `{"data":[]}`)
	}
}

func TestKitsuGenresProxyRejectsUnsupportedPathsAndMethods(t *testing.T) {
	handler := newKitsuGenresProxy(&url.URL{}, http.DefaultClient)

	pathResponse := httptest.NewRecorder()
	handler.ServeHTTP(pathResponse, httptest.NewRequest(http.MethodGet, "/api/genres/1", nil))
	if pathResponse.Code != http.StatusNotFound {
		t.Fatalf("unsupported path status = %d, want %d", pathResponse.Code, http.StatusNotFound)
	}

	methodResponse := httptest.NewRecorder()
	handler.ServeHTTP(methodResponse, httptest.NewRequest(http.MethodPost, "/api/genres", nil))
	if methodResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method status = %d, want %d", methodResponse.Code, http.StatusMethodNotAllowed)
	}
}
