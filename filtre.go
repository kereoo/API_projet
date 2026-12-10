package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

const (
	localCatalogAPIPath = "/api/catalogue"
	localGenresAPIPath  = "/api/genres"
	catalogPageSize     = 20
)

type catalogFilters struct {
	title       string
	animeType   string
	genreID     string
	seasonCount *int
	offset      int
}

type catalogFilterHandler struct {
	animeURL *url.URL
	client   *http.Client

	seasonCacheMu sync.RWMutex
	seasonCache   map[string]int
}

type catalogAnime struct {
	ID         string `json:"id"`
	Attributes struct {
		Titles         map[string]string `json:"titles"`
		CanonicalTitle string            `json:"canonicalTitle"`
		Subtype        string            `json:"subtype"`
	} `json:"attributes"`
}

type catalogAnimePage struct {
	Data []json.RawMessage `json:"data"`
}

type catalogFilterResponse struct {
	Data         []json.RawMessage `json:"data"`
	NextOffset   int               `json:"nextOffset"`
	HasMore      bool              `json:"hasMore"`
	SeasonErrors int               `json:"seasonErrors"`
}

type catalogCandidate struct {
	rawAnime json.RawMessage
	animeID  string
}

type kitsuResourceRef struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type kitsuResource struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Attributes struct {
		Role      string `json:"role"`
		Subtype   string `json:"subtype"`
		StartDate string `json:"startDate"`
	} `json:"attributes"`
	Relationships struct {
		MediaRelationships struct {
			Data []kitsuResourceRef `json:"data"`
		} `json:"mediaRelationships"`
		Source struct {
			Data *kitsuResourceRef `json:"data"`
		} `json:"source"`
		Destination struct {
			Data *kitsuResourceRef `json:"data"`
		} `json:"destination"`
	} `json:"relationships"`
}

type kitsuRelationsResponse struct {
	Data     json.RawMessage `json:"data"`
	Included []kitsuResource `json:"included"`
}

func registerCatalogFilterRoutes(mux *http.ServeMux, animeURL *url.URL, client *http.Client) {
	handler := &catalogFilterHandler{
		animeURL:    animeURL,
		client:      client,
		seasonCache: make(map[string]int),
	}
	mux.Handle(localCatalogAPIPath, handler)

	genresURL := *animeURL
	genresURL.Path = strings.TrimSuffix(genresURL.Path, "/anime") + "/genres"
	mux.Handle(localGenresAPIPath, newKitsuGenresProxy(&genresURL, client))
}

func newKitsuGenresProxy(genresURL *url.URL, client *http.Client) http.Handler {
	return newKitsuProxy(genresURL, localGenresAPIPath, isKitsuGenresPath, client)
}

func isKitsuGenresPath(path string) bool {
	return path == localGenresAPIPath
}

func (h *catalogFilterHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filters, err := parseCatalogFilters(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	page, err := h.fetchCatalogPage(r.Context(), filters)
	if err != nil {
		log.Printf("Kitsu catalog request failed: %v", err)
		http.Error(w, "Kitsu catalog is unavailable", http.StatusBadGateway)
		return
	}

	result := catalogFilterResponse{
		Data:       make([]json.RawMessage, 0, len(page.Data)),
		NextOffset: filters.offset + len(page.Data),
		HasMore:    len(page.Data) == catalogPageSize,
	}
	candidates := make([]catalogCandidate, 0, len(page.Data))

	for _, rawAnime := range page.Data {
		var anime catalogAnime
		if err := json.Unmarshal(rawAnime, &anime); err != nil {
			log.Printf("Invalid anime in Kitsu catalog response: %v", err)
			http.Error(w, "Kitsu returned invalid anime data", http.StatusBadGateway)
			return
		}

		if !matchesCatalogTitle(anime, filters.title) {
			continue
		}
		if filters.animeType == "anime" && strings.EqualFold(anime.Attributes.Subtype, "movie") {
			continue
		}
		candidates = append(candidates, catalogCandidate{rawAnime: rawAnime, animeID: anime.ID})
	}

	if filters.seasonCount == nil {
		for _, candidate := range candidates {
			result.Data = append(result.Data, candidate.rawAnime)
		}
	} else {
		result.Data, result.SeasonErrors = h.filterBySeasonCount(r.Context(), candidates, *filters.seasonCount)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("Kitsu catalog response encode failed: %v", err)
	}
}

func parseCatalogFilters(values url.Values) (catalogFilters, error) {
	filters := catalogFilters{
		title:     strings.TrimSpace(values.Get("filter")),
		animeType: values.Get("type"),
		genreID:   values.Get("genre"),
	}

	if filters.animeType != "" && filters.animeType != "anime" && filters.animeType != "movie" {
		return catalogFilters{}, fmt.Errorf("invalid anime type")
	}

	if filters.genreID != "" {
		genreID, err := strconv.Atoi(filters.genreID)
		if err != nil || genreID < 1 {
			return catalogFilters{}, fmt.Errorf("invalid genre")
		}
	}

	if rawSeasons := values.Get("seasons"); rawSeasons != "" {
		seasonCount, err := strconv.Atoi(rawSeasons)
		if err != nil || seasonCount < 0 {
			return catalogFilters{}, fmt.Errorf("invalid season count")
		}
		filters.seasonCount = &seasonCount
	}

	if rawOffset := values.Get("offset"); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil || offset < 0 {
			return catalogFilters{}, fmt.Errorf("invalid offset")
		}
		filters.offset = offset
	}

	return filters, nil
}

func (h *catalogFilterHandler) fetchCatalogPage(ctx context.Context, filters catalogFilters) (catalogAnimePage, error) {
	targetURL := *h.animeURL
	query := url.Values{
		"sort":         {"-userCount"},
		"page[limit]":  {strconv.Itoa(catalogPageSize)},
		"page[offset]": {strconv.Itoa(filters.offset)},
	}
	if filters.title != "" {
		query.Set("filter[text]", filters.title)
	}
	if filters.genreID != "" {
		query.Set("filter[genres]", filters.genreID)
	}
	if filters.animeType == "movie" {
		query.Set("filter[subtype]", "movie")
	}
	targetURL.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL.String(), nil)
	if err != nil {
		return catalogAnimePage{}, fmt.Errorf("create Kitsu catalog request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.api+json")

	response, err := h.client.Do(request)
	if err != nil {
		return catalogAnimePage{}, err
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return catalogAnimePage{}, fmt.Errorf("Kitsu catalog returned status %d", response.StatusCode)
	}

	var page catalogAnimePage
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&page); err != nil {
		return catalogAnimePage{}, fmt.Errorf("decode Kitsu catalog response: %w", err)
	}
	return page, nil
}

func (h *catalogFilterHandler) filterBySeasonCount(ctx context.Context, candidates []catalogCandidate, desiredCount int) ([]json.RawMessage, int) {
	const batchSize = 4
	matches := make([]json.RawMessage, 0, len(candidates))
	failures := 0

	for start := 0; start < len(candidates); start += batchSize {
		end := start + batchSize
		if end > len(candidates) {
			end = len(candidates)
		}
		batch := candidates[start:end]

		type seasonResult struct {
			count int
			err   error
		}
		results := make([]seasonResult, len(batch))
		var waitGroup sync.WaitGroup
		for index, candidate := range batch {
			index, animeID := index, candidate.animeID
			waitGroup.Add(1)
			go func() {
				defer waitGroup.Done()
				results[index].count, results[index].err = h.franchiseSeasonCount(ctx, animeID)
			}()
		}
		waitGroup.Wait()

		for index, result := range results {
			if result.err != nil {
				failures++
				log.Printf("Unable to calculate seasons for anime %s: %v", batch[index].animeID, result.err)
				continue
			}
			if result.count == desiredCount {
				matches = append(matches, batch[index].rawAnime)
			}
		}
	}

	return matches, failures
}

func matchesCatalogTitle(anime catalogAnime, title string) bool {
	if title == "" {
		return true
	}

	title = strings.ToLower(title)
	if strings.Contains(strings.ToLower(anime.Attributes.CanonicalTitle), title) {
		return true
	}
	for _, localizedTitle := range anime.Attributes.Titles {
		if strings.Contains(strings.ToLower(localizedTitle), title) {
			return true
		}
	}
	return false
}

func (h *catalogFilterHandler) franchiseSeasonCount(ctx context.Context, animeID string) (int, error) {
	h.seasonCacheMu.RLock()
	seasonCount, cached := h.seasonCache[animeID]
	h.seasonCacheMu.RUnlock()
	if cached {
		return seasonCount, nil
	}

	if animeID == "" {
		return 0, fmt.Errorf("anime has no ID")
	}

	found := make(map[string]kitsuResource)
	queued := map[string]bool{animeID: true}
	visited := make(map[string]bool)
	queue := []string{animeID}

	for len(queue) > 0 {
		batch := make([]string, 0, 4)
		for len(queue) > 0 && len(batch) < cap(batch) {
			id := queue[0]
			queue = queue[1:]
			if visited[id] {
				continue
			}
			visited[id] = true
			batch = append(batch, id)
		}

		responses, err := h.fetchAnimeRelationsBatch(ctx, batch)
		if err != nil {
			return 0, err
		}

		for _, relationResponse := range responses {
			var anime kitsuResource
			if err := json.Unmarshal(relationResponse.Data, &anime); err != nil {
				return 0, fmt.Errorf("decode anime relations: %w", err)
			}
			if anime.ID == "" {
				return 0, fmt.Errorf("Kitsu returned an anime without an ID")
			}
			found[anime.ID] = anime

			relatedIDs := getCatalogRelatedAnimeIDs(anime, relationResponse.Included)
			relatedSet := make(map[string]bool, len(relatedIDs))
			for _, id := range relatedIDs {
				relatedSet[id] = true
			}
			for _, item := range relationResponse.Included {
				if item.Type == "anime" && relatedSet[item.ID] {
					found[item.ID] = item
				}
			}
			for _, id := range relatedIDs {
				if !visited[id] && !queued[id] {
					queue = append(queue, id)
					queued[id] = true
				}
			}
		}
	}

	for _, anime := range found {
		if strings.EqualFold(anime.Attributes.Subtype, "tv") {
			seasonCount++
		}
	}

	h.seasonCacheMu.Lock()
	for id := range found {
		h.seasonCache[id] = seasonCount
	}
	h.seasonCacheMu.Unlock()

	return seasonCount, nil
}

func (h *catalogFilterHandler) fetchAnimeRelationsBatch(ctx context.Context, animeIDs []string) ([]kitsuRelationsResponse, error) {
	type result struct {
		response kitsuRelationsResponse
		err      error
	}

	results := make([]result, len(animeIDs))
	var waitGroup sync.WaitGroup

	for index, animeID := range animeIDs {
		index, animeID := index, animeID
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			results[index].response, results[index].err = h.fetchAnimeRelations(ctx, animeID)
		}()
	}
	waitGroup.Wait()

	responses := make([]kitsuRelationsResponse, len(results))
	for index, item := range results {
		if item.err != nil {
			return nil, item.err
		}
		responses[index] = item.response
	}
	return responses, nil
}

func (h *catalogFilterHandler) fetchAnimeRelations(ctx context.Context, animeID string) (kitsuRelationsResponse, error) {
	if !isNumericID(animeID) {
		return kitsuRelationsResponse{}, fmt.Errorf("invalid anime ID %q", animeID)
	}

	targetURL := *h.animeURL
	targetURL.Path += "/" + animeID
	targetURL.RawQuery = url.Values{
		"include": {"mediaRelationships,mediaRelationships.destination,mediaRelationships.source"},
	}.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL.String(), nil)
	if err != nil {
		return kitsuRelationsResponse{}, fmt.Errorf("create anime relations request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.api+json")

	response, err := h.client.Do(request)
	if err != nil {
		return kitsuRelationsResponse{}, err
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return kitsuRelationsResponse{}, fmt.Errorf("Kitsu relations returned status %d for anime %s", response.StatusCode, animeID)
	}

	var relationResponse kitsuRelationsResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&relationResponse); err != nil {
		return kitsuRelationsResponse{}, fmt.Errorf("decode anime relations for %s: %w", animeID, err)
	}
	return relationResponse, nil
}

func getCatalogRelatedAnimeIDs(anime kitsuResource, included []kitsuResource) []string {
	relations := make(map[string]kitsuResource)
	animes := make(map[string]kitsuResource)
	for _, item := range included {
		switch item.Type {
		case "mediaRelationships":
			relations[item.ID] = item
		case "anime":
			animes[item.ID] = item
		}
	}

	related := make(map[string]bool)
	for _, relationRef := range anime.Relationships.MediaRelationships.Data {
		relation, exists := relations[relationRef.ID]
		if !exists {
			continue
		}

		role := normalizeCatalogRole(relation.Attributes.Role)
		var target *kitsuResourceRef
		source := relation.Relationships.Source.Data
		destination := relation.Relationships.Destination.Data
		if source != nil && source.Type == "anime" && source.ID != anime.ID {
			target = source
		}
		if destination != nil && destination.Type == "anime" && destination.ID != anime.ID {
			target = destination
		}
		if target == nil {
			continue
		}

		targetAnime, included := animes[target.ID]
		subtype := strings.ToLower(targetAnime.Attributes.Subtype)
		if role == "prequel" || role == "sequel" || (role == "sidestory" && included && subtype == "movie") {
			related[target.ID] = true
		}
	}

	ids := make([]string, 0, len(related))
	for id := range related {
		ids = append(ids, id)
	}
	return ids
}

func normalizeCatalogRole(role string) string {
	return strings.Map(func(character rune) rune {
		if character >= 'A' && character <= 'Z' {
			return character + ('a' - 'A')
		}
		if character >= 'a' && character <= 'z' {
			return character
		}
		return -1
	}, role)
}

func isNumericID(id string) bool {
	if id == "" {
		return false
	}
	for _, character := range id {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
