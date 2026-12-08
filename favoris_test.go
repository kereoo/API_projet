package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestFavoritesStorePersistsFavoritesPerSession(t *testing.T) {
	path := t.TempDir() + "/favoris.json"
	store, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}

	favorites := []Favorite{{
		ID: "anime-1",
		Attributes: FavoriteAttributes{
			Titles:         map[string]string{"en": "Example"},
			CanonicalTitle: "Example",
			PosterImage:    map[string]string{"small": "https://example.test/poster.jpg"},
		},
	}}
	if err := store.Replace("session-a", favorites); err != nil {
		t.Fatal(err)
	}
	updatedFavorites := []Favorite{{
		ID: "anime-2",
		Attributes: FavoriteAttributes{
			Titles:      map[string]string{},
			PosterImage: map[string]string{},
		},
	}}
	if err := store.Replace("session-a", updatedFavorites); err != nil {
		t.Fatal(err)
	}
	if got := store.Get("session-b"); len(got) != 0 {
		t.Fatalf("another session received favorites: %#v", got)
	}

	reloaded, err := NewFavoritesStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Get("session-a"); !reflect.DeepEqual(got, updatedFavorites) {
		t.Fatalf("persisted favorites = %#v, want %#v", got, updatedFavorites)
	}
}

func TestFavoritesHandlerScopesSessionsAndEnforcesLimit(t *testing.T) {
	store, err := NewFavoritesStore(t.TempDir() + "/favoris.json")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewFavoritesHandler(store)

	firstSession := httptest.NewRecorder()
	handler.ServeHTTP(firstSession, httptest.NewRequest(http.MethodGet, "/api/favorites", nil))
	if firstSession.Code != http.StatusOK {
		t.Fatalf("initial GET status = %d, want %d", firstSession.Code, http.StatusOK)
	}
	cookies := firstSession.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("initial GET set %d cookies, want one", len(cookies))
	}

	payload, err := json.Marshal([]Favorite{{ID: "anime-1"}})
	if err != nil {
		t.Fatal(err)
	}
	putRequest := httptest.NewRequest(http.MethodPut, "/api/favorites", strings.NewReader(string(payload)))
	putRequest.AddCookie(cookies[0])
	putResponse := httptest.NewRecorder()
	handler.ServeHTTP(putResponse, putRequest)
	if putResponse.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want %d: %s", putResponse.Code, http.StatusOK, putResponse.Body.String())
	}

	otherSession := httptest.NewRecorder()
	handler.ServeHTTP(otherSession, httptest.NewRequest(http.MethodGet, "/api/favorites", nil))
	var otherFavorites []Favorite
	if err := json.Unmarshal(otherSession.Body.Bytes(), &otherFavorites); err != nil {
		t.Fatal(err)
	}
	if len(otherFavorites) != 0 {
		t.Fatalf("new session received favorites: %#v", otherFavorites)
	}

	tooMany := make([]Favorite, maxFavorites+1)
	for i := range tooMany {
		tooMany[i].ID = strings.Repeat("a", i+1)
	}
	payload, err = json.Marshal(tooMany)
	if err != nil {
		t.Fatal(err)
	}
	limitRequest := httptest.NewRequest(http.MethodPut, "/api/favorites", strings.NewReader(string(payload)))
	limitRequest.AddCookie(cookies[0])
	limitResponse := httptest.NewRecorder()
	handler.ServeHTTP(limitResponse, limitRequest)
	if limitResponse.Code != http.StatusBadRequest {
		t.Fatalf("PUT with too many favorites status = %d, want %d", limitResponse.Code, http.StatusBadRequest)
	}
}
