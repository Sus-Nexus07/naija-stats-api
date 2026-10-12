package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// writeJSON writes a JSON response with status code and Content-Type header.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] failed to write JSON response: %v", err)
	}
}

// writeError writes a JSON error response with status code.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// parsePositiveID validates and parses a positive integer ID from a URL parameter.
func parsePositiveID(param string) (int, error) {
	param = strings.TrimSpace(param)
	if param == "" {
		return 0, errors.New("ID is required")
	}
	id, err := strconv.Atoi(param)
	if err != nil || id <= 0 {
		return 0, errors.New("ID must be a positive integer")
	}
	return id, nil
}

// maxRequestBodyBytes defines the maximum allowed size (1 MiB) for JSON request bodies.
const maxRequestBodyBytes = 1 << 20 // 1 MiB

// decodeJSON decodes the request body, rejecting oversized payloads, unknown fields, and trailing data.
func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(target); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return ErrRequestEntityTooLarge
		}
		if errors.Is(err, io.EOF) {
			return errors.New("request body is empty")
		}
		return fmt.Errorf("invalid request body: %w", err)
	}

	// Verify the stream contains only the single decoded value followed by EOF
	var trailing struct{}
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return ErrRequestEntityTooLarge
		}
		return errors.New("request body contains multiple JSON values or trailing data")
	}

	return nil
}

// parsePagination extracts page and limit from query parameters if present.
func parsePagination(r *http.Request) (page int, limit int, hasPagination bool, err error) {
	query := r.URL.Query()
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	if pageStr == "" && limitStr == "" {
		return 0, 0, false, nil
	}

	page = 1
	limit = 10

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p <= 0 {
			return 0, 0, false, errors.New("'page' parameter must be a positive integer")
		}
		page = p
	}

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l <= 0 {
			return 0, 0, false, errors.New("'limit' parameter must be a positive integer")
		}
		if l > 100 {
			return 0, 0, false, errors.New("'limit' parameter cannot exceed 100")
		}
		limit = l
	}

	return page, limit, true, nil
}

// paginateSlice slices an arbitrary slice according to page and limit parameters safely.
func paginateSlice[T any](items []T, page int, limit int) PaginatedResponse[T] {
	total := len(items)
	totalPages := 0
	if total > 0 && limit > 0 {
		totalPages = 1 + (total-1)/limit
	}

	if total == 0 || page < 1 || limit < 1 || page > totalPages {
		return PaginatedResponse[T]{
			Data:       []T{},
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		}
	}

	start := (page - 1) * limit
	if start >= total || start < 0 {
		return PaginatedResponse[T]{
			Data:       []T{},
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		}
	}

	var end int
	if limit >= total-start {
		end = total
	} else {
		end = start + limit
	}

	return PaginatedResponse[T]{
		Data:       items[start:end],
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// handleGetPlayers handles GET /players with search, filter, and pagination.
func (s *Store) handleGetPlayers(w http.ResponseWriter, r *http.Request) {
	filter := PlayerFilter{
		Country: r.URL.Query().Get("country"),
		Team:    r.URL.Query().Get("team"),
		Search:  r.URL.Query().Get("search"),
	}

	page, limit, paginated, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	players := s.ListPlayers(filter)

	if paginated {
		writeJSON(w, http.StatusOK, paginateSlice(players, page, limit))
		return
	}

	writeJSON(w, http.StatusOK, players)
}

// handleCreatePlayer handles POST /players.
func (s *Store) handleCreatePlayer(w http.ResponseWriter, r *http.Request) {
	var req CreatePlayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		if errors.Is(err, ErrRequestEntityTooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "field 'name' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Team) == "" {
		writeError(w, http.StatusBadRequest, "field 'team' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Country) == "" {
		writeError(w, http.StatusBadRequest, "field 'country' is required and cannot be empty")
		return
	}

	player, err := s.CreatePlayer(req)
	if err != nil {
		log.Printf("[ERROR] failed to create player: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to persist player record")
		return
	}

	writeJSON(w, http.StatusCreated, player)
}

// handleGetPlayerByID handles GET /players/{id}.
func (s *Store) handleGetPlayerByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	player, err := s.GetPlayer(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "player not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to get player %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, player)
}

// handleUpdatePlayerByID handles PUT /players/{id}.
func (s *Store) handleUpdatePlayerByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req UpdatePlayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		if errors.Is(err, ErrRequestEntityTooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "field 'name' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Team) == "" {
		writeError(w, http.StatusBadRequest, "field 'team' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Country) == "" {
		writeError(w, http.StatusBadRequest, "field 'country' is required and cannot be empty")
		return
	}

	player, err := s.UpdatePlayer(id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "player not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to update player %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to persist player update")
		return
	}

	writeJSON(w, http.StatusOK, player)
}

// handleDeletePlayerByID handles DELETE /players/{id}.
func (s *Store) handleDeletePlayerByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = s.DeletePlayer(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "player not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to delete player %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to persist player deletion")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleGetTeams handles GET /teams with search, filter, and pagination.
func (s *Store) handleGetTeams(w http.ResponseWriter, r *http.Request) {
	filter := TeamFilter{
		Country: r.URL.Query().Get("country"),
		Search:  r.URL.Query().Get("search"),
	}

	page, limit, paginated, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	teams := s.ListTeams(filter)

	if paginated {
		writeJSON(w, http.StatusOK, paginateSlice(teams, page, limit))
		return
	}

	writeJSON(w, http.StatusOK, teams)
}

// handleCreateTeam handles POST /teams.
func (s *Store) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
	var req CreateTeamRequest
	if err := decodeJSON(w, r, &req); err != nil {
		if errors.Is(err, ErrRequestEntityTooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "field 'name' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Country) == "" {
		writeError(w, http.StatusBadRequest, "field 'country' is required and cannot be empty")
		return
	}

	team, err := s.CreateTeam(req)
	if err != nil {
		log.Printf("[ERROR] failed to create team: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to persist team record")
		return
	}

	writeJSON(w, http.StatusCreated, team)
}

// handleGetTeamByID handles GET /teams/{id}.
func (s *Store) handleGetTeamByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	team, err := s.GetTeam(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "team not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to get team %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, team)
}

// handleUpdateTeamByID handles PUT /teams/{id}.
func (s *Store) handleUpdateTeamByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req UpdateTeamRequest
	if err := decodeJSON(w, r, &req); err != nil {
		if errors.Is(err, ErrRequestEntityTooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "field 'name' is required and cannot be empty")
		return
	}
	if strings.TrimSpace(req.Country) == "" {
		writeError(w, http.StatusBadRequest, "field 'country' is required and cannot be empty")
		return
	}

	team, err := s.UpdateTeam(id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "team not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to update team %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to persist team update")
		return
	}

	writeJSON(w, http.StatusOK, team)
}

// handleDeleteTeamByID handles DELETE /teams/{id}.
func (s *Store) handleDeleteTeamByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = s.DeleteTeam(id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "team not found")
			return
		}
		if errors.Is(err, ErrAmbiguousID) {
			writeError(w, http.StatusConflict, fmt.Sprintf("data integrity conflict: %v", err))
			return
		}
		log.Printf("[ERROR] failed to delete team %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to persist team deletion")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RegisterRoutes registers all player and team routes onto an http.ServeMux.
func (s *Store) RegisterRoutes(mux *http.ServeMux) {
	// Players endpoints
	mux.HandleFunc("GET /players", s.handleGetPlayers)
	mux.HandleFunc("POST /players", s.handleCreatePlayer)
	mux.HandleFunc("GET /players/{id}", s.handleGetPlayerByID)
	mux.HandleFunc("PUT /players/{id}", s.handleUpdatePlayerByID)
	mux.HandleFunc("DELETE /players/{id}", s.handleDeletePlayerByID)

	// Teams endpoints
	mux.HandleFunc("GET /teams", s.handleGetTeams)
	mux.HandleFunc("POST /teams", s.handleCreateTeam)
	mux.HandleFunc("GET /teams/{id}", s.handleGetTeamByID)
	mux.HandleFunc("PUT /teams/{id}", s.handleUpdateTeamByID)
	mux.HandleFunc("DELETE /teams/{id}", s.handleDeleteTeamByID)
}
