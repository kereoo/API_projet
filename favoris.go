package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	maxFavorites       = 10
	maxFavoritesBody   = 1 << 20
	favoritesCookie    = "anime_explorer_session"
	favoritesCookieAge = 60 * 60 * 24 * 365
)

type Favorite struct {
	ID         string             `json:"id"`
	Attributes FavoriteAttributes `json:"attributes"`
}

type FavoriteAttributes struct {
	Titles         map[string]string `json:"titles"`
	CanonicalTitle string            `json:"canonicalTitle"`
	PosterImage    map[string]string `json:"posterImage"`
}

type FavoritesStore struct {
	path     string
	mu       sync.Mutex
	sessions map[string][]Favorite
}

func NewFavoritesStore(path string) (*FavoritesStore, error) {
	store := &FavoritesStore{
		path:     path,
		sessions: make(map[string][]Favorite),
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read favorites: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return store, nil
	}
	if err := json.Unmarshal(data, &store.sessions); err != nil {
		return nil, fmt.Errorf("decode favorites: %w", err)
	}
	if store.sessions == nil {
		store.sessions = make(map[string][]Favorite)
	}

	return store, nil
}

func (s *FavoritesStore) Get(sessionID string) []Favorite {
	s.mu.Lock()
	defer s.mu.Unlock()

	return cloneFavorites(s.sessions[sessionID])
}

func (s *FavoritesStore) Replace(sessionID string, favorites []Favorite) error {
	if sessionID == "" {
		return errors.New("missing favorites session")
	}
	if len(favorites) > maxFavorites {
		return fmt.Errorf("a maximum of %d favorites is allowed", maxFavorites)
	}

	favorites = cloneFavorites(favorites)
	seen := make(map[string]struct{}, len(favorites))
	for i := range favorites {
		favorites[i].ID = strings.TrimSpace(favorites[i].ID)
		if favorites[i].ID == "" {
			return errors.New("favorite ID is required")
		}
		if _, exists := seen[favorites[i].ID]; exists {
			return fmt.Errorf("duplicate favorite ID: %s", favorites[i].ID)
		}
		seen[favorites[i].ID] = struct{}{}
		if favorites[i].Attributes.Titles == nil {
			favorites[i].Attributes.Titles = map[string]string{}
		}
		if favorites[i].Attributes.PosterImage == nil {
			favorites[i].Attributes.PosterImage = map[string]string{}
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	next := make(map[string][]Favorite, len(s.sessions)+1)
	for id, items := range s.sessions {
		next[id] = cloneFavorites(items)
	}
	if len(favorites) == 0 {
		delete(next, sessionID)
	} else {
		next[sessionID] = cloneFavorites(favorites)
	}

	if err := s.write(next); err != nil {
		return err
	}
	s.sessions = next
	return nil
}

func (s *FavoritesStore) write(sessions map[string][]Favorite) error {
	data, err := json.MarshalIndent(sessions, "", "  ")
	if err != nil {
		return fmt.Errorf("encode favorites: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return fmt.Errorf("create favorites directory: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(s.path), ".favoris-*.tmp")
	if err != nil {
		return fmt.Errorf("create favorites file: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0600); err != nil {
		file.Close()
		return fmt.Errorf("set favorites file permissions: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write favorites file: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync favorites file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close favorites file: %w", err)
	}
	if err := os.Rename(tempPath, s.path); err != nil {
		return fmt.Errorf("replace favorites file: %w", err)
	}
	return nil
}

func cloneFavorites(favorites []Favorite) []Favorite {
	cloned := make([]Favorite, len(favorites))
	for i, favorite := range favorites {
		cloned[i] = favorite
		cloned[i].Attributes.Titles = cloneStringMap(favorite.Attributes.Titles)
		cloned[i].Attributes.PosterImage = cloneStringMap(favorite.Attributes.PosterImage)
	}
	return cloned
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	cloned := make(map[string]string, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}

func NewFavoritesHandler(store *FavoritesStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPut {
			w.Header().Set("Allow", "GET, PUT")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		sessionID, err := ensureFavoritesSession(w, r)
		if err != nil {
			http.Error(w, "unable to create favorites session", http.StatusInternalServerError)
			return
		}

		if r.Method == http.MethodGet {
			writeFavoritesJSON(w, http.StatusOK, store.Get(sessionID))
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxFavoritesBody)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var favorites []Favorite
		if err := decoder.Decode(&favorites); err != nil {
			http.Error(w, "invalid favorites payload", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "invalid favorites payload", http.StatusBadRequest)
			return
		}
		if favorites == nil {
			http.Error(w, "favorites must be a JSON array", http.StatusBadRequest)
			return
		}

		if err := store.Replace(sessionID, favorites); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeFavoritesJSON(w, http.StatusOK, store.Get(sessionID))
	})
}

func ensureFavoritesSession(w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(favoritesCookie); err == nil {
		if decoded, err := base64.RawURLEncoding.DecodeString(cookie.Value); err == nil && len(decoded) == 32 {
			return cookie.Value, nil
		}
	}

	randomID := make([]byte, 32)
	if _, err := rand.Read(randomID); err != nil {
		return "", err
	}
	sessionID := base64.RawURLEncoding.EncodeToString(randomID)
	http.SetCookie(w, &http.Cookie{
		Name:     favoritesCookie,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   favoritesCookieAge,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	return sessionID, nil
}

func writeFavoritesJSON(w http.ResponseWriter, status int, favorites []Favorite) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(favorites); err != nil {
		http.Error(w, "unable to encode favorites", http.StatusInternalServerError)
	}
}
