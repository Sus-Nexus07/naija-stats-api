package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// saveJSONAtomic serializes data to a temporary file and atomically moves
// it to the destination file. This prevents partial file corruption.
func saveJSONAtomic(filename string, data any) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	bytes = append(bytes, '\n')

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %q: %w", dir, err)
	}

	tmpFile, err := os.CreateTemp(dir, "tmp-*.json")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	if _, err := tmpFile.Write(bytes); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write data: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to sync temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, filename); err != nil {
		return fmt.Errorf("failed to rename temp file to %q: %w", filename, err)
	}

	return nil
}

// loadJSON reads and parses a JSON file into target.
// Returns os.ErrNotExist if the file is missing.
// Returns an error if the file exists but is empty or contains malformed JSON.
func loadJSON(filename string, target any) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	trimmed := strings.TrimSpace(string(data))
	if len(trimmed) == 0 {
		return fmt.Errorf("file %q is empty", filename)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("file %q contains invalid JSON: %w", filename, err)
	}
	return nil
}

// inspectPlayerIDs finds the max player ID and detects duplicate IDs.
func inspectPlayerIDs(players []Player) (nextID int, duplicates []int) {
	counts := make(map[int]int)
	maxID := 0
	for _, p := range players {
		counts[p.ID]++
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	for id, count := range counts {
		if count > 1 {
			duplicates = append(duplicates, id)
		}
	}
	sort.Ints(duplicates)
	nextID = maxID + 1
	if nextID < 1 {
		nextID = 1
	}
	return nextID, duplicates
}

// inspectTeamIDs finds the max team ID and detects duplicate IDs.
func inspectTeamIDs(teams []Team) (nextID int, duplicates []int) {
	counts := make(map[int]int)
	maxID := 0
	for _, t := range teams {
		counts[t.ID]++
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	for id, count := range counts {
		if count > 1 {
			duplicates = append(duplicates, id)
		}
	}
	sort.Ints(duplicates)
	nextID = maxID + 1
	if nextID < 1 {
		nextID = 1
	}
	return nextID, duplicates
}

// PlayerFilter specifies criteria for filtering players.
type PlayerFilter struct {
	Country string
	Team    string
	Search  string
}

// TeamFilter specifies criteria for filtering teams.
type TeamFilter struct {
	Country string
	Search  string
}

// Store manages thread-safe in-memory records backed by atomic JSON persistence.
type Store struct {
	mu           sync.RWMutex
	playersFile  string
	teamsFile    string
	players      []Player
	teams        []Team
	nextPlayerID int
	nextTeamID   int
}

// NewStore loads existing JSON files or initializes clean state if files do not exist.
func NewStore(playersFile, teamsFile string) (*Store, error) {
	s := &Store{
		playersFile:  playersFile,
		teamsFile:    teamsFile,
		players:      make([]Player, 0),
		teams:        make([]Team, 0),
		nextPlayerID: 1,
		nextTeamID:   1,
	}

	// 1. Load players
	var loadedPlayers []Player
	err := loadJSON(playersFile, &loadedPlayers)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("[INFO] %s not found; starting with empty players collection", playersFile)
		} else {
			return nil, fmt.Errorf("failed to load players from %s: %w", playersFile, err)
		}
	} else {
		s.players = loadedPlayers
		nextID, duplicates := inspectPlayerIDs(loadedPlayers)
		s.nextPlayerID = nextID
		if len(duplicates) > 0 {
			log.Printf("[WARNING] Duplicate player ID(s) detected in %s: %v. ID counter advanced to %d.",
				playersFile, duplicates, s.nextPlayerID)
		}
	}

	// 2. Load teams
	var loadedTeams []Team
	err = loadJSON(teamsFile, &loadedTeams)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Printf("[INFO] %s not found; starting with empty teams collection", teamsFile)
		} else {
			return nil, fmt.Errorf("failed to load teams from %s: %w", teamsFile, err)
		}
	} else {
		s.teams = loadedTeams
		nextID, duplicates := inspectTeamIDs(loadedTeams)
		s.nextTeamID = nextID
		if len(duplicates) > 0 {
			log.Printf("[WARNING] Duplicate team ID(s) detected in %s: %v. ID counter advanced to %d.",
				teamsFile, duplicates, s.nextTeamID)
		}
	}

	return s, nil
}

// ListPlayers returns players matching the given filter.
func (s *Store) ListPlayers(filter PlayerFilter) []Player {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Player, 0, len(s.players))
	country := strings.TrimSpace(strings.ToLower(filter.Country))
	team := strings.TrimSpace(strings.ToLower(filter.Team))
	search := strings.TrimSpace(strings.ToLower(filter.Search))

	for _, p := range s.players {
		if country != "" && !strings.EqualFold(p.Country, country) {
			continue
		}
		if team != "" && !strings.EqualFold(p.Team, team) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(p.Name), search) {
			continue
		}
		result = append(result, p)
	}
	return result
}

// GetPlayer retrieves a player by ID. Returns ErrAmbiguousID if multiple records share the ID.
func (s *Store) GetPlayer(id int) (Player, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var matches []Player
	for _, p := range s.players {
		if p.ID == id {
			matches = append(matches, p)
		}
	}
	if len(matches) == 0 {
		return Player{}, ErrNotFound
	}
	if len(matches) > 1 {
		return Player{}, fmt.Errorf("%w: ID %d appears %d times", ErrAmbiguousID, id, len(matches))
	}
	return matches[0], nil
}

// CreatePlayer creates a player, persists to disk atomically, and updates in-memory state.
func (s *Store) CreatePlayer(req CreatePlayerRequest) (Player, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	created := Player{
		ID:      s.nextPlayerID,
		Name:    strings.TrimSpace(req.Name),
		Team:    strings.TrimSpace(req.Team),
		Country: strings.TrimSpace(req.Country),
	}

	// Prepare staged copy
	staged := make([]Player, len(s.players)+1)
	copy(staged, s.players)
	staged[len(s.players)] = created

	// Persist before mutating state
	if err := saveJSONAtomic(s.playersFile, staged); err != nil {
		return Player{}, fmt.Errorf("persistence failure: %w", err)
	}

	s.players = staged
	s.nextPlayerID++
	return created, nil
}

// UpdatePlayer updates a player by ID.
func (s *Store) UpdatePlayer(id int, req UpdatePlayerRequest) (Player, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var matchIndices []int
	for i, p := range s.players {
		if p.ID == id {
			matchIndices = append(matchIndices, i)
		}
	}
	if len(matchIndices) == 0 {
		return Player{}, ErrNotFound
	}
	if len(matchIndices) > 1 {
		return Player{}, fmt.Errorf("%w: ID %d has multiple records; operation aborted", ErrAmbiguousID, id)
	}

	idx := matchIndices[0]
	updated := Player{
		ID:      id,
		Name:    strings.TrimSpace(req.Name),
		Team:    strings.TrimSpace(req.Team),
		Country: strings.TrimSpace(req.Country),
	}

	staged := make([]Player, len(s.players))
	copy(staged, s.players)
	staged[idx] = updated

	if err := saveJSONAtomic(s.playersFile, staged); err != nil {
		return Player{}, fmt.Errorf("persistence failure: %w", err)
	}

	s.players = staged
	return updated, nil
}

// DeletePlayer deletes a player by ID.
func (s *Store) DeletePlayer(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var matchIndices []int
	for i, p := range s.players {
		if p.ID == id {
			matchIndices = append(matchIndices, i)
		}
	}
	if len(matchIndices) == 0 {
		return ErrNotFound
	}
	if len(matchIndices) > 1 {
		return fmt.Errorf("%w: ID %d has multiple records; operation aborted", ErrAmbiguousID, id)
	}

	idx := matchIndices[0]
	staged := make([]Player, 0, len(s.players)-1)
	staged = append(staged, s.players[:idx]...)
	staged = append(staged, s.players[idx+1:]...)

	if err := saveJSONAtomic(s.playersFile, staged); err != nil {
		return fmt.Errorf("persistence failure: %w", err)
	}

	s.players = staged
	return nil
}

// ListTeams returns teams matching the given filter.
func (s *Store) ListTeams(filter TeamFilter) []Team {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Team, 0, len(s.teams))
	country := strings.TrimSpace(strings.ToLower(filter.Country))
	search := strings.TrimSpace(strings.ToLower(filter.Search))

	for _, t := range s.teams {
		if country != "" && !strings.EqualFold(t.Country, country) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(t.Name), search) {
			continue
		}
		result = append(result, t)
	}
	return result
}

// GetTeam retrieves a team by ID. Returns ErrAmbiguousID if multiple records share the ID.
func (s *Store) GetTeam(id int) (Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var matches []Team
	for _, t := range s.teams {
		if t.ID == id {
			matches = append(matches, t)
		}
	}
	if len(matches) == 0 {
		return Team{}, ErrNotFound
	}
	if len(matches) > 1 {
		return Team{}, fmt.Errorf("%w: ID %d appears %d times", ErrAmbiguousID, id, len(matches))
	}
	return matches[0], nil
}

// CreateTeam creates a team, persists to disk atomically, and updates in-memory state.
func (s *Store) CreateTeam(req CreateTeamRequest) (Team, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	created := Team{
		ID:      s.nextTeamID,
		Name:    strings.TrimSpace(req.Name),
		Country: strings.TrimSpace(req.Country),
	}

	staged := make([]Team, len(s.teams)+1)
	copy(staged, s.teams)
	staged[len(s.teams)] = created

	if err := saveJSONAtomic(s.teamsFile, staged); err != nil {
		return Team{}, fmt.Errorf("persistence failure: %w", err)
	}

	s.teams = staged
	s.nextTeamID++
	return created, nil
}

// UpdateTeam updates a team by ID.
func (s *Store) UpdateTeam(id int, req UpdateTeamRequest) (Team, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var matchIndices []int
	for i, t := range s.teams {
		if t.ID == id {
			matchIndices = append(matchIndices, i)
		}
	}
	if len(matchIndices) == 0 {
		return Team{}, ErrNotFound
	}
	if len(matchIndices) > 1 {
		return Team{}, fmt.Errorf("%w: ID %d has multiple records; operation aborted", ErrAmbiguousID, id)
	}

	idx := matchIndices[0]
	updated := Team{
		ID:      id,
		Name:    strings.TrimSpace(req.Name),
		Country: strings.TrimSpace(req.Country),
	}

	staged := make([]Team, len(s.teams))
	copy(staged, s.teams)
	staged[idx] = updated

	if err := saveJSONAtomic(s.teamsFile, staged); err != nil {
		return Team{}, fmt.Errorf("persistence failure: %w", err)
	}

	s.teams = staged
	return updated, nil
}

// DeleteTeam deletes a team by ID.
func (s *Store) DeleteTeam(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var matchIndices []int
	for i, t := range s.teams {
		if t.ID == id {
			matchIndices = append(matchIndices, i)
		}
	}
	if len(matchIndices) == 0 {
		return ErrNotFound
	}
	if len(matchIndices) > 1 {
		return fmt.Errorf("%w: ID %d has multiple records; operation aborted", ErrAmbiguousID, id)
	}

	idx := matchIndices[0]
	staged := make([]Team, 0, len(s.teams)-1)
	staged = append(staged, s.teams[:idx]...)
	staged = append(staged, s.teams[idx+1:]...)

	if err := saveJSONAtomic(s.teamsFile, staged); err != nil {
		return fmt.Errorf("persistence failure: %w", err)
	}

	s.teams = staged
	return nil
}
