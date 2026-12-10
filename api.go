package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	kitsuAnimeAPI      = "https://kitsu.io/api/edge/anime"
	localAnimeAPIPath  = "/api/anime"
	localGenresAPIPath = "/api/genres"
)

func NewAPIHandler(favorites *FavoritesStore) (http.Handler, error) {
	kitsuURL, err := url.Parse(kitsuAnimeAPI)
	if err != nil {
		return nil, fmt.Errorf("parse Kitsu API URL: %w", err)
	}

	mux := http.NewServeMux()
	client := &http.Client{Timeout: 20 * time.Second}
	animeHandler := newKitsuAnimeProxy(kitsuURL, client)
	mux.Handle(localAnimeAPIPath, animeHandler)
	mux.Handle(localAnimeAPIPath+"/", animeHandler)
	genresURL := *kitsuURL
	genresURL.Path = strings.TrimSuffix(genresURL.Path, "/anime") + "/genres"
	mux.Handle(localGenresAPIPath, newKitsuGenresProxy(&genresURL, client))
	mux.Handle("/api/favorites", NewFavoritesHandler(favorites))
	return mux, nil
}

func newKitsuAnimeProxy(kitsuURL *url.URL, client *http.Client) http.Handler {
	return newKitsuProxy(kitsuURL, localAnimeAPIPath, isKitsuAnimePath, client)
}

func newKitsuGenresProxy(kitsuURL *url.URL, client *http.Client) http.Handler {
	return newKitsuProxy(kitsuURL, localGenresAPIPath, isKitsuGenresPath, client)
}

func newKitsuProxy(kitsuURL *url.URL, localPath string, isAllowedPath func(string) bool, client *http.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if !isAllowedPath(r.URL.Path) {
			http.NotFound(w, r)
			return
		}

		targetURL := *kitsuURL
		targetURL.Path += strings.TrimPrefix(r.URL.Path, localPath)
		targetURL.RawQuery = r.URL.RawQuery

		request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL.String(), nil)
		if err != nil {
			http.Error(w, "unable to create Kitsu API request", http.StatusInternalServerError)
			return
		}
		request.Header.Set("Accept", "application/vnd.api+json")

		response, err := client.Do(request)
		if err != nil {
			log.Printf("Kitsu API request failed: %v", err)
			http.Error(w, "Kitsu API is unavailable", http.StatusBadGateway)
			return
		}
		defer response.Body.Close()

		for _, header := range []string{"Cache-Control", "Content-Type", "ETag", "Last-Modified"} {
			for _, value := range response.Header.Values(header) {
				w.Header().Add(header, value)
			}
		}
		w.WriteHeader(response.StatusCode)
		if _, err := io.Copy(w, response.Body); err != nil {
			log.Printf("Kitsu API response copy failed: %v", err)
		}
	})
}

func isKitsuGenresPath(path string) bool {
	return path == localGenresAPIPath
}

func isKitsuAnimePath(path string) bool {
	if path == localAnimeAPIPath {
		return true
	}
	if !strings.HasPrefix(path, localAnimeAPIPath+"/") {
		return false
	}

	id := strings.TrimPrefix(path, localAnimeAPIPath+"/")
	if id == "" || strings.Contains(id, "/") {
		return false
	}
	for _, character := range id {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
