package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestCatalogFilterHandlerFiltersTitlesAndTypes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/edge/anime" {
			t.Errorf("upstream path = %q, want %q", r.URL.Path, "/api/edge/anime")
		}
		if r.URL.Query().Get("filter[text]") != "Attack" {
			t.Errorf("upstream title filter = %q, want Attack", r.URL.Query().Get("filter[text]"))
		}
		if r.URL.Query().Get("page[limit]") != "20" {
			t.Errorf("upstream page limit = %q, want 20", r.URL.Query().Get("page[limit]"))
		}
		_, _ = w.Write([]byte(`{"data":[
			{"id":"1","attributes":{"titles":{"en":"Attack on Titan"},"canonicalTitle":"Attack on Titan","subtype":"TV"}},
			{"id":"2","attributes":{"titles":{"en":"Attack on Titan: The Movie"},"canonicalTitle":"Attack on Titan: The Movie","subtype":"movie"}},
			{"id":"3","attributes":{"titles":{"en":"Other Anime"},"canonicalTitle":"Other Anime","subtype":"TV"}}
		]}`))
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL + "/api/edge/anime")
	if err != nil {
		t.Fatal(err)
	}
	handler := &catalogFilterHandler{
		animeURL:    target,
		client:      upstream.Client(),
		seasonCache: make(map[string]int),
	}
	request := httptest.NewRequest(http.MethodGet, "/api/catalogue?filter=Attack&type=anime", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var result catalogFilterResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result.Data) != 1 {
		t.Fatalf("results = %d, want 1", len(result.Data))
	}
	var anime catalogAnime
	if err := json.Unmarshal(result.Data[0], &anime); err != nil {
		t.Fatal(err)
	}
	if anime.ID != "1" {
		t.Fatalf("result ID = %q, want 1", anime.ID)
	}
	if result.NextOffset != 3 || result.HasMore {
		t.Fatalf("pagination = offset %d, hasMore %t; want offset 3, hasMore false", result.NextOffset, result.HasMore)
	}
}

func TestCatalogFilterHandlerFiltersGenreAndSeasonCount(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/edge/anime":
			if r.URL.Query().Get("filter[genres]") != "1" {
				t.Errorf("upstream genre filter = %q, want 1", r.URL.Query().Get("filter[genres]"))
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"1","attributes":{"titles":{"en":"Example"},"canonicalTitle":"Example","subtype":"TV"}}]}`))
		case "/api/edge/anime/1":
			_, _ = w.Write([]byte(`{"data":{"id":"1","type":"anime","attributes":{"subtype":"TV"},"relationships":{"mediaRelationships":{"data":[{"id":"r12","type":"mediaRelationships"}]}}},"included":[{"id":"r12","type":"mediaRelationships","attributes":{"role":"sequel"},"relationships":{"source":{"data":{"id":"1","type":"anime"}},"destination":{"data":{"id":"2","type":"anime"}}}},{"id":"2","type":"anime","attributes":{"subtype":"TV"}}]}`))
		case "/api/edge/anime/2":
			_, _ = w.Write([]byte(`{"data":{"id":"2","type":"anime","attributes":{"subtype":"TV"},"relationships":{"mediaRelationships":{"data":[{"id":"r12","type":"mediaRelationships"},{"id":"r23","type":"mediaRelationships"}]}}},"included":[{"id":"r12","type":"mediaRelationships","attributes":{"role":"prequel"},"relationships":{"source":{"data":{"id":"1","type":"anime"}},"destination":{"data":{"id":"2","type":"anime"}}}},{"id":"r23","type":"mediaRelationships","attributes":{"role":"sequel"},"relationships":{"source":{"data":{"id":"2","type":"anime"}},"destination":{"data":{"id":"3","type":"anime"}}}},{"id":"3","type":"anime","attributes":{"subtype":"TV"}}]}`))
		case "/api/edge/anime/3":
			_, _ = w.Write([]byte(`{"data":{"id":"3","type":"anime","attributes":{"subtype":"TV"},"relationships":{"mediaRelationships":{"data":[{"id":"r23","type":"mediaRelationships"}]}}},"included":[{"id":"r23","type":"mediaRelationships","attributes":{"role":"prequel"},"relationships":{"source":{"data":{"id":"2","type":"anime"}},"destination":{"data":{"id":"3","type":"anime"}}}}]}`))
		default:
			t.Errorf("unexpected upstream path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL + "/api/edge/anime")
	if err != nil {
		t.Fatal(err)
	}
	handler := &catalogFilterHandler{
		animeURL:    target,
		client:      upstream.Client(),
		seasonCache: make(map[string]int),
	}
	request := httptest.NewRequest(http.MethodGet, "/api/catalogue?genre=1&seasons=3", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	var result catalogFilterResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result.Data) != 1 {
		t.Fatalf("results = %d, want 1", len(result.Data))
	}
	if result.SeasonErrors != 0 {
		t.Fatalf("season errors = %d, want 0", result.SeasonErrors)
	}
}
