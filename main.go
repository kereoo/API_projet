package main

import (
	"log"
	"net/http"
	"path/filepath"
)

func main() {
	store, err := NewFavoritesStore(filepath.Join("data", "favoris.json"))
	if err != nil {
		log.Fatal(err)
	}

	apiHandler, err := NewAPIHandler(store)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler)
	mux.HandleFunc("/", serveIndex)
	mux.HandleFunc("/Css/style.css", serveAsset("Css/style.css"))
	mux.HandleFunc("/js/app.js", serveAsset("js/app.js"))

	const address = "127.0.0.1:8080"
	log.Printf("Anime Explorer disponible sur http://%s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" && r.URL.Path != "/catalogue" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func serveAsset(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+path {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, path)
	}
}
