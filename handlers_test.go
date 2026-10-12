package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// setupTestServer spins up an isolated Store and ServeMux using a temporary directory.
func setupTestServer(t *testing.T) (*Store, *http.ServeMux) {
	t.Helper()
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("setupTestServer: failed to create store: %v", err)
	}

	mux := http.NewServeMux()
	store.RegisterRoutes(mux)
	return store, mux
}

// TestPlayers_CRUD_Success covers the full happy-path lifecycle of a Player.
func TestPlayers_CRUD_Success(t *testing.T) {
	_, mux := setupTestServer(t)

	// 1. Initially GET /players should be empty
	req := httptest.NewRequest(http.MethodGet, "/players", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("expected empty JSON array, got: %s", rec.Body.String())
	}

	// 2. POST /players to create a player
	createBody := `{"name":"Victor Osimhen","team":"Galatasaray","country":"Nigeria"}`
	req = httptest.NewRequest(http.MethodPost, "/players", bytes.NewBufferString(createBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var created Player
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if created.ID != 1 || created.Name != "Victor Osimhen" || created.Team != "Galatasaray" {
		t.Errorf("unexpected created player: %+v", created)
	}

	// 3. GET /players/1 to retrieve the created player
	req = httptest.NewRequest(http.MethodGet, "/players/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	var fetched Player
	if err := json.Unmarshal(rec.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if fetched.ID != 1 || fetched.Name != "Victor Osimhen" {
		t.Errorf("unexpected fetched player: %+v", fetched)
	}

	// 4. PUT /players/1 to update the player
	updateBody := `{"name":"Victor Osimhen","team":"Napoli","country":"Nigeria"}`
	req = httptest.NewRequest(http.MethodPut, "/players/1", bytes.NewBufferString(updateBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	var updated Player
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if updated.Team != "Napoli" {
		t.Errorf("expected team Napoli, got %s", updated.Team)
	}

	// 5. DELETE /players/1
	req = httptest.NewRequest(http.MethodDelete, "/players/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d", rec.Code)
	}

	// 6. Verify player is gone
	req = httptest.NewRequest(http.MethodGet, "/players/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found after deletion, got %d", rec.Code)
	}
}

// TestTeams_CRUD_Success covers the full happy-path lifecycle of a Team.
func TestTeams_CRUD_Success(t *testing.T) {
	_, mux := setupTestServer(t)

	// 1. Initially GET /teams is empty
	req := httptest.NewRequest(http.MethodGet, "/teams", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("expected empty array, got %s", rec.Body.String())
	}

	// 2. POST /teams to create a team
	createBody := `{"name":"Enyimba FC","country":"Nigeria"}`
	req = httptest.NewRequest(http.MethodPost, "/teams", bytes.NewBufferString(createBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var created Team
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode team: %v", err)
	}
	if created.ID != 1 || created.Name != "Enyimba FC" {
		t.Errorf("unexpected created team: %+v", created)
	}

	// 3. GET /teams/1
	req = httptest.NewRequest(http.MethodGet, "/teams/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	// 4. PUT /teams/1
	updateBody := `{"name":"Enyimba International FC","country":"Nigeria"}`
	req = httptest.NewRequest(http.MethodPut, "/teams/1", bytes.NewBufferString(updateBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
	var updated Team
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("failed to decode updated team: %v", err)
	}
	if updated.Name != "Enyimba International FC" {
		t.Errorf("expected updated name, got %s", updated.Name)
	}

	// 5. DELETE /teams/1
	req = httptest.NewRequest(http.MethodDelete, "/teams/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d", rec.Code)
	}

	// 6. Verify team is deleted
	req = httptest.NewRequest(http.MethodGet, "/teams/1", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found, got %d", rec.Code)
	}
}

// TestHandlers_InvalidAndMalformedIDs verifies rejection of non-positive or non-numeric IDs.
func TestHandlers_InvalidAndMalformedIDs(t *testing.T) {
	_, mux := setupTestServer(t)

	invalidPaths := []string{
		"/players/0",
		"/players/-1",
		"/players/abc",
		"/players/1.5",
		"/teams/0",
		"/teams/-5",
		"/teams/xyz",
	}

	for _, path := range invalidPaths {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("for path %s, expected 400 Bad Request, got %d", path, rec.Code)
		}
	}
}

// TestHandlers_NonExistentIDs verifies 404 Not Found for missing IDs.
func TestHandlers_NonExistentIDs(t *testing.T) {
	_, mux := setupTestServer(t)

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/players/999"},
		{http.MethodPut, "/players/999"},
		{http.MethodDelete, "/players/999"},
		{http.MethodGet, "/teams/999"},
		{http.MethodPut, "/teams/999"},
		{http.MethodDelete, "/teams/999"},
	}

	for _, tc := range endpoints {
		var req *http.Request
		if tc.method == http.MethodPut {
			var body string
			if strings.HasPrefix(tc.path, "/players") {
				body = `{"name":"A","team":"B","country":"C"}`
			} else {
				body = `{"name":"A","country":"C"}`
			}
			req = httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(body))
		} else {
			req = httptest.NewRequest(tc.method, tc.path, nil)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("[%s %s] expected 404 Not Found, got %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

// TestHandlers_RequestValidation verifies rejection of empty bodies, malformed JSON,
// unknown fields, trailing tokens, and missing required fields.
func TestHandlers_RequestValidation(t *testing.T) {
	_, mux := setupTestServer(t)

	testCases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"empty body", http.MethodPost, "/players", ""},
		{"malformed json", http.MethodPost, "/players", `{"name": "broken`},
		{"unknown field", http.MethodPost, "/players", `{"name":"Victor","team":"Napoli","country":"Nigeria","extra":123}`},
		{"trailing token", http.MethodPost, "/players", `{"name":"Victor","team":"Napoli","country":"Nigeria"} {"extra":1}`},
		{"missing name", http.MethodPost, "/players", `{"name":"","team":"Napoli","country":"Nigeria"}`},
		{"missing team", http.MethodPost, "/players", `{"name":"Victor","team":"   ","country":"Nigeria"}`},
		{"missing country", http.MethodPost, "/players", `{"name":"Victor","team":"Napoli","country":""}`},
		{"team empty name", http.MethodPost, "/teams", `{"name":"","country":"Nigeria"}`},
		{"team missing country", http.MethodPost, "/teams", `{"name":"Enyimba","country":""}`},
		{"team unknown field", http.MethodPost, "/teams", `{"name":"Enyimba","country":"Nigeria","id":10}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected 400 Bad Request, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// TestHandlers_UnsupportedMethods verifies 405 Method Not Allowed for unsupported verbs.
func TestHandlers_UnsupportedMethods(t *testing.T) {
	_, mux := setupTestServer(t)

	unsupported := []struct {
		method string
		path   string
	}{
		{http.MethodPatch, "/players"},
		{http.MethodDelete, "/players"},
		{http.MethodPatch, "/players/1"},
		{http.MethodPatch, "/teams"},
		{http.MethodDelete, "/teams"},
		{http.MethodPatch, "/teams/1"},
	}

	for _, tc := range unsupported {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("[%s %s] expected 405 Method Not Allowed, got %d", tc.method, tc.path, rec.Code)
		}
	}
}

// TestHandlers_SearchAndFiltering tests query parameter filtering for players and teams.
func TestHandlers_SearchAndFiltering(t *testing.T) {
	store, mux := setupTestServer(t)

	// Seed players
	store.CreatePlayer(CreatePlayerRequest{Name: "Victor Osimhen", Team: "Napoli", Country: "Nigeria"})
	store.CreatePlayer(CreatePlayerRequest{Name: "Samuel Chukwueze", Team: "AC Milan", Country: "Nigeria"})
	store.CreatePlayer(CreatePlayerRequest{Name: "Ademola Lookman", Team: "Atalanta", Country: "Nigeria"})
	store.CreatePlayer(CreatePlayerRequest{Name: "Alex Iwobi", Team: "Fulham", Country: "Nigeria"})
	store.CreatePlayer(CreatePlayerRequest{Name: "Calvin Bassey", Team: "Fulham", Country: "Nigeria"})
	store.CreatePlayer(CreatePlayerRequest{Name: "Kylian Mbappe", Team: "Real Madrid", Country: "France"})

	// 1. Filter by country=Nigeria
	req := httptest.NewRequest(http.MethodGet, "/players?country=nigeria", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var nigerianPlayers []Player
	if err := json.Unmarshal(rec.Body.Bytes(), &nigerianPlayers); err != nil {
		t.Fatalf("failed to decode response for GET /players?country=nigeria: %v; body: %s", err, rec.Body.String())
	}
	if len(nigerianPlayers) != 5 {
		t.Errorf("expected 5 Nigerian players, got %d", len(nigerianPlayers))
	}

	// 2. Filter by team=Fulham
	req = httptest.NewRequest(http.MethodGet, "/players?team=fulham", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var fulhamPlayers []Player
	if err := json.Unmarshal(rec.Body.Bytes(), &fulhamPlayers); err != nil {
		t.Fatalf("failed to decode response for GET /players?team=fulham: %v; body: %s", err, rec.Body.String())
	}
	if len(fulhamPlayers) != 2 {
		t.Errorf("expected 2 Fulham players, got %d", len(fulhamPlayers))
	}

	// 3. Filter by search=victor
	req = httptest.NewRequest(http.MethodGet, "/players?search=victor", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var searchResults []Player
	if err := json.Unmarshal(rec.Body.Bytes(), &searchResults); err != nil {
		t.Fatalf("failed to decode response for GET /players?search=victor: %v; body: %s", err, rec.Body.String())
	}
	if len(searchResults) != 1 || searchResults[0].Name != "Victor Osimhen" {
		t.Errorf("expected Victor Osimhen, got %+v", searchResults)
	}

	// 4. Combined filter: country=Nigeria and team=Fulham and search=Alex
	req = httptest.NewRequest(http.MethodGet, "/players?country=Nigeria&team=Fulham&search=Alex", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var combined []Player
	if err := json.Unmarshal(rec.Body.Bytes(), &combined); err != nil {
		t.Fatalf("failed to decode response for GET /players?country=Nigeria&team=Fulham&search=Alex: %v; body: %s", err, rec.Body.String())
	}
	if len(combined) != 1 || combined[0].Name != "Alex Iwobi" {
		t.Errorf("expected Alex Iwobi, got %+v", combined)
	}

	// 5. Team filtering
	store.CreateTeam(CreateTeamRequest{Name: "Rangers International", Country: "Nigeria"})
	store.CreateTeam(CreateTeamRequest{Name: "Enyimba", Country: "Nigeria"})
	store.CreateTeam(CreateTeamRequest{Name: "Arsenal", Country: "England"})

	req = httptest.NewRequest(http.MethodGet, "/teams?search=rangers", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var teamResults []Team
	if err := json.Unmarshal(rec.Body.Bytes(), &teamResults); err != nil {
		t.Fatalf("failed to decode response for GET /teams?search=rangers: %v; body: %s", err, rec.Body.String())
	}
	if len(teamResults) != 1 || teamResults[0].Name != "Rangers International" {
		t.Errorf("expected Rangers International, got %+v", teamResults)
	}
}

// TestHandlers_Pagination tests page and limit parameters, bounds, and metadata.
func TestHandlers_Pagination(t *testing.T) {
	store, mux := setupTestServer(t)

	// Populate 5 players
	for i := 1; i <= 5; i++ {
		store.CreatePlayer(CreatePlayerRequest{
			Name:    "Player",
			Team:    "Team",
			Country: "Nigeria",
		})
	}

	// 1. Page 1, limit 2
	req := httptest.NewRequest(http.MethodGet, "/players?page=1&limit=2", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var paged PaginatedResponse[Player]
	if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
		t.Fatalf("failed to decode paginated response: %v", err)
	}

	if len(paged.Data) != 2 || paged.Total != 5 || paged.TotalPages != 3 || paged.Page != 1 || paged.Limit != 2 {
		t.Errorf("unexpected pagination metadata: %+v", paged)
	}

	// 2. Page 3, limit 2 (last page with 1 item)
	req = httptest.NewRequest(http.MethodGet, "/players?page=3&limit=2", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
		t.Fatalf("failed to decode response for page 3: %v; body: %s", err, rec.Body.String())
	}
	if len(paged.Data) != 1 {
		t.Errorf("expected 1 player on page 3, got %d", len(paged.Data))
	}

	// 3. Page 4, limit 2 (out of bounds returns empty data slice, not error)
	req = httptest.NewRequest(http.MethodGet, "/players?page=4&limit=2", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
		t.Fatalf("failed to decode response for page 4: %v; body: %s", err, rec.Body.String())
	}
	if len(paged.Data) != 0 {
		t.Errorf("expected 0 players on page 4, got %d", len(paged.Data))
	}

	// 4. Invalid pagination parameters
	invalidQueries := []string{
		"/players?page=0",
		"/players?page=-1",
		"/players?page=abc",
		"/players?limit=0",
		"/players?limit=-5",
		"/players?limit=101",
	}

	for _, path := range invalidQueries {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("for path %s, expected 400 Bad Request, got %d", path, rec.Code)
		}
	}
}

// TestHandlers_Pagination_OverflowAndEdgeCases verifies that hostile or extreme page
// parameters do not panic or wrap arithmetic into negative slice boundaries.
func TestHandlers_Pagination_OverflowAndEdgeCases(t *testing.T) {
	store, mux := setupTestServer(t)

	// Populate 3 players
	for i := 1; i <= 3; i++ {
		store.CreatePlayer(CreatePlayerRequest{
			Name:    fmt.Sprintf("Player %d", i),
			Team:    "Test FC",
			Country: "Nigeria",
		})
	}

	hostileCases := []struct {
		name string
		url  string
	}{
		{"page beyond total", "/players?page=999&limit=10"},
		{"extreme 64-bit int page", "/players?page=5000000000000000000&limit=100"},
		{"platform max integer page", fmt.Sprintf("/players?page=%d&limit=10", math.MaxInt)},
	}

	for _, tc := range hostileCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
			}

			var paged PaginatedResponse[Player]
			if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
				t.Fatalf("failed to decode response for %s: %v", tc.url, err)
			}

			if len(paged.Data) != 0 {
				t.Errorf("expected empty data array for %s, got %d items", tc.url, len(paged.Data))
			}
			if paged.Total != 3 {
				t.Errorf("expected total=3, got %d", paged.Total)
			}
		})
	}

	// Test pagination on an empty dataset
	emptyStore, emptyMux := setupTestServer(t)
	_ = emptyStore
	req := httptest.NewRequest(http.MethodGet, "/players?page=1&limit=10", nil)
	rec := httptest.NewRecorder()
	emptyMux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for empty collection pagination, got %d", rec.Code)
	}

	var paged PaginatedResponse[Player]
	if err := json.Unmarshal(rec.Body.Bytes(), &paged); err != nil {
		t.Fatalf("failed to decode empty collection pagination response: %v", err)
	}
	if len(paged.Data) != 0 || paged.Total != 0 || paged.TotalPages != 0 {
		t.Errorf("unexpected empty collection pagination response: %+v", paged)
	}
}

// TestHandlers_StrictTrailingJSONValidation ensures that payloads with trailing delimiters,
// extra JSON values, or trailing non-whitespace characters are strictly rejected.
func TestHandlers_StrictTrailingJSONValidation(t *testing.T) {
	store, mux := setupTestServer(t)

	// 1. Valid JSON followed only by whitespace must succeed
	validWithWhitespace := "{\"name\":\"Alex Iwobi\",\"team\":\"Fulham\",\"country\":\"Nigeria\"}   \n\t  \n"
	req := httptest.NewRequest(http.MethodPost, "/players", bytes.NewBufferString(validWithWhitespace))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for valid JSON with trailing whitespace, got %d: %s", rec.Code, rec.Body.String())
	}

	initialPlayerCount := len(store.ListPlayers(PlayerFilter{}))
	if initialPlayerCount != 1 {
		t.Fatalf("expected 1 player created, got %d", initialPlayerCount)
	}

	// 2. Reject payloads with trailing closing brace, bracket, second value, or garbage
	invalidPayloads := []struct {
		name string
		body string
	}{
		{"trailing closing brace", `{"name":"Calvin Bassey","team":"Fulham","country":"Nigeria"} }`},
		{"trailing closing bracket", `{"name":"Calvin Bassey","team":"Fulham","country":"Nigeria"} ]`},
		{"second top-level value", `{"name":"Calvin Bassey","team":"Fulham","country":"Nigeria"} {"name":"Extra"}`},
		{"trailing text garbage", `{"name":"Calvin Bassey","team":"Fulham","country":"Nigeria"} trailing`},
	}

	for _, tc := range invalidPayloads {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/players", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected 400 Bad Request for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}

			// Ensure store was NOT mutated
			currentCount := len(store.ListPlayers(PlayerFilter{}))
			if currentCount != initialPlayerCount {
				t.Errorf("store was mutated despite invalid trailing JSON in %s! count changed from %d to %d",
					tc.name, initialPlayerCount, currentCount)
			}
		})
	}
}

// TestHandlers_RequestBodySizeLimit verifies that payloads exceeding the 1 MiB limit
// receive 413 Request Entity Too Large and do not mutate the store, while payloads
// just below the 1 MiB limit are accepted across all four JSON write endpoints.
func TestHandlers_RequestBodySizeLimit(t *testing.T) {
	// 1. Oversized payloads (> 1 MiB) rejected with 413 across all 4 JSON write endpoints
	t.Run("oversized bodies rejected with 413 and store unmutated", func(t *testing.T) {
		store, mux := setupTestServer(t)

		// Seed initial player and team for PUT tests
		p, err := store.CreatePlayer(CreatePlayerRequest{Name: "Original Player", Team: "Original FC", Country: "Nigeria"})
		if err != nil {
			t.Fatalf("failed to seed initial player: %v", err)
		}
		tm, err := store.CreateTeam(CreateTeamRequest{Name: "Original Team", Country: "Nigeria"})
		if err != nil {
			t.Fatalf("failed to seed initial team: %v", err)
		}

		oversizedPadding := strings.Repeat("A", (1<<20)+1024)
		oversizedPlayerBody := fmt.Sprintf(`{"name":"%s","team":"Fulham","country":"Nigeria"}`, oversizedPadding)
		oversizedTeamBody := fmt.Sprintf(`{"name":"%s","country":"Nigeria"}`, oversizedPadding)

		endpoints := []struct {
			name   string
			method string
			path   string
			body   string
		}{
			{"POST /players", http.MethodPost, "/players", oversizedPlayerBody},
			{"PUT /players/{id}", http.MethodPut, fmt.Sprintf("/players/%d", p.ID), oversizedPlayerBody},
			{"POST /teams", http.MethodPost, "/teams", oversizedTeamBody},
			{"PUT /teams/{id}", http.MethodPut, fmt.Sprintf("/teams/%d", tm.ID), oversizedTeamBody},
		}

		for _, tc := range endpoints {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != http.StatusRequestEntityTooLarge {
					t.Fatalf("[%s] expected 413 Request Entity Too Large, got %d: %s", tc.name, rec.Code, rec.Body.String())
				}

				var errResp map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
					t.Fatalf("[%s] failed to decode error response: %v", tc.name, err)
				}
				if !strings.Contains(errResp["error"], "request entity too large") {
					t.Errorf("[%s] expected error message to mention request entity too large, got: %s", tc.name, errResp["error"])
				}
			})
		}

		// Verify store state is completely unmutated: counts and original record fields
		players := store.ListPlayers(PlayerFilter{})
		if len(players) != 1 || players[0].Name != "Original Player" {
			t.Errorf("players collection was mutated by oversized requests: %+v", players)
		}
		teams := store.ListTeams(TeamFilter{})
		if len(teams) != 1 || teams[0].Name != "Original Team" {
			t.Errorf("teams collection was mutated by oversized requests: %+v", teams)
		}
	})

	// 2. Boundary payloads just below the 1 MiB limit are accepted across all 4 JSON write endpoints
	t.Run("boundary bodies just below 1 MiB accepted", func(t *testing.T) {
		store, mux := setupTestServer(t)

		// Seed initial player and team for PUT tests
		p, err := store.CreatePlayer(CreatePlayerRequest{Name: "Initial P", Team: "Initial FC", Country: "Nigeria"})
		if err != nil {
			t.Fatalf("failed to seed initial player: %v", err)
		}
		tm, err := store.CreateTeam(CreateTeamRequest{Name: "Initial T", Country: "Nigeria"})
		if err != nil {
			t.Fatalf("failed to seed initial team: %v", err)
		}

		// Construct payload lengths just below 1 MiB (exactly 1<<20 - 256 bytes)
		playerWrapperLen := len(`{"name":"","team":"FC","country":"Nigeria"}`)
		playerPaddingLen := (1 << 20) - 256 - playerWrapperLen
		expectedPlayerName := strings.Repeat("B", playerPaddingLen)
		justBelowPlayerBody := fmt.Sprintf(`{"name":"%s","team":"FC","country":"Nigeria"}`, expectedPlayerName)

		teamWrapperLen := len(`{"name":"","country":"Nigeria"}`)
		teamPaddingLen := (1 << 20) - 256 - teamWrapperLen
		expectedTeamName := strings.Repeat("C", teamPaddingLen)
		justBelowTeamBody := fmt.Sprintf(`{"name":"%s","country":"Nigeria"}`, expectedTeamName)

		boundaryEndpoints := []struct {
			name           string
			method         string
			path           string
			body           string
			expectedStatus int
			verify         func(t *testing.T, rec *httptest.ResponseRecorder)
		}{
			{
				name:           "POST /players just below limit",
				method:         http.MethodPost,
				path:           "/players",
				body:           justBelowPlayerBody,
				expectedStatus: http.StatusCreated,
				verify: func(t *testing.T, rec *httptest.ResponseRecorder) {
					var created Player
					if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
						t.Fatalf("failed to decode response for POST /players: %v; body: %s", err, rec.Body.String())
					}
					stored, err := store.GetPlayer(created.ID)
					if err != nil {
						t.Fatalf("stored player %d not found after POST: %v", created.ID, err)
					}
					if stored.Name != expectedPlayerName {
						t.Errorf("stored player name does not match expected submitted name (got len %d, want len %d)", len(stored.Name), len(expectedPlayerName))
					}
				},
			},
			{
				name:           "PUT /players/{id} just below limit",
				method:         http.MethodPut,
				path:           fmt.Sprintf("/players/%d", p.ID),
				body:           justBelowPlayerBody,
				expectedStatus: http.StatusOK,
				verify: func(t *testing.T, rec *httptest.ResponseRecorder) {
					stored, err := store.GetPlayer(p.ID)
					if err != nil {
						t.Fatalf("stored player %d not found after PUT: %v", p.ID, err)
					}
					if stored.Name != expectedPlayerName {
						t.Errorf("stored player name does not match expected submitted name (got len %d, want len %d)", len(stored.Name), len(expectedPlayerName))
					}
				},
			},
			{
				name:           "POST /teams just below limit",
				method:         http.MethodPost,
				path:           "/teams",
				body:           justBelowTeamBody,
				expectedStatus: http.StatusCreated,
				verify: func(t *testing.T, rec *httptest.ResponseRecorder) {
					var created Team
					if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
						t.Fatalf("failed to decode response for POST /teams: %v; body: %s", err, rec.Body.String())
					}
					stored, err := store.GetTeam(created.ID)
					if err != nil {
						t.Fatalf("stored team %d not found after POST: %v", created.ID, err)
					}
					if stored.Name != expectedTeamName {
						t.Errorf("stored team name does not match expected submitted name (got len %d, want len %d)", len(stored.Name), len(expectedTeamName))
					}
				},
			},
			{
				name:           "PUT /teams/{id} just below limit",
				method:         http.MethodPut,
				path:           fmt.Sprintf("/teams/%d", tm.ID),
				body:           justBelowTeamBody,
				expectedStatus: http.StatusOK,
				verify: func(t *testing.T, rec *httptest.ResponseRecorder) {
					stored, err := store.GetTeam(tm.ID)
					if err != nil {
						t.Fatalf("stored team %d not found after PUT: %v", tm.ID, err)
					}
					if stored.Name != expectedTeamName {
						t.Errorf("stored team name does not match expected submitted name (got len %d, want len %d)", len(stored.Name), len(expectedTeamName))
					}
				},
			},
		}

		for _, tc := range boundaryEndpoints {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tc.expectedStatus {
					t.Fatalf("[%s] expected %d, got %d: %s", tc.name, tc.expectedStatus, rec.Code, rec.Body.String())
				}

				tc.verify(t, rec)
			})
		}
	})
}
