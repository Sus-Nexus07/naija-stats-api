package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestStorage_NewStore_EmptyOrMissing ensures missing files initialize cleanly
// without corrupting data or throwing unexpected errors.
func TestStorage_NewStore_EmptyOrMissing(t *testing.T) {
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("expected NewStore to succeed on missing files, got: %v", err)
	}

	if len(store.ListPlayers(PlayerFilter{})) != 0 {
		t.Errorf("expected 0 players, got %d", len(store.ListPlayers(PlayerFilter{})))
	}
	if len(store.ListTeams(TeamFilter{})) != 0 {
		t.Errorf("expected 0 teams, got %d", len(store.ListTeams(TeamFilter{})))
	}
	if store.nextPlayerID != 1 {
		t.Errorf("expected nextPlayerID=1, got %d", store.nextPlayerID)
	}
	if store.nextTeamID != 1 {
		t.Errorf("expected nextTeamID=1, got %d", store.nextTeamID)
	}
}

// TestStorage_NewStore_CorruptedJSON ensures corrupted files trigger a fatal error
// and are never silently overwritten with an empty array.
func TestStorage_NewStore_CorruptedJSON(t *testing.T) {
	tempDir := t.TempDir()
	corruptedFile := filepath.Join(tempDir, "corrupted.json")
	if err := os.WriteFile(corruptedFile, []byte("{not valid json"), 0644); err != nil {
		t.Fatalf("failed to create fixture: %v", err)
	}
	validFile := filepath.Join(tempDir, "valid.json")

	_, err := NewStore(corruptedFile, validFile)
	if err == nil {
		t.Fatalf("expected error when loading corrupted JSON, got nil")
	}

	// Verify original file content was preserved and not overwritten
	content, _ := os.ReadFile(corruptedFile)
	if string(content) != "{not valid json" {
		t.Errorf("corrupted file was modified or overwritten: %s", string(content))
	}
}

// TestStorage_NewStore_EmptyFile ensures zero-byte files are not treated as valid arrays.
func TestStorage_NewStore_EmptyFile(t *testing.T) {
	tempDir := t.TempDir()
	emptyFile := filepath.Join(tempDir, "empty.json")
	if err := os.WriteFile(emptyFile, []byte(""), 0644); err != nil {
		t.Fatalf("failed to create fixture: %v", err)
	}
	validFile := filepath.Join(tempDir, "valid.json")

	_, err := NewStore(emptyFile, validFile)
	if err == nil {
		t.Fatalf("expected error for empty file, got nil")
	}
}

// TestStorage_IDReconstructionAndGaps tests max ID + 1 calculation and preserving gaps.
func TestStorage_IDReconstructionAndGaps(t *testing.T) {
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	// Fixture with gaps: IDs 1, 3, 7
	fixture := `[
		{"id": 1, "name": "Player 1", "team": "Team A", "country": "Nigeria"},
		{"id": 3, "name": "Player 3", "team": "Team B", "country": "Nigeria"},
		{"id": 7, "name": "Player 7", "team": "Team C", "country": "Nigeria"}
	]`
	if err := os.WriteFile(playersFile, []byte(fixture), 0644); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	if store.nextPlayerID != 8 {
		t.Fatalf("expected nextPlayerID to be 8 (max 7 + 1), got %d", store.nextPlayerID)
	}

	// Create a new player and verify it receives ID 8
	created, err := store.CreatePlayer(CreatePlayerRequest{
		Name:    "New Player",
		Team:    "Team D",
		Country: "Nigeria",
	})
	if err != nil {
		t.Fatalf("CreatePlayer failed: %v", err)
	}
	if created.ID != 8 {
		t.Errorf("expected created player to have ID 8, got %d", created.ID)
	}
	if store.nextPlayerID != 9 {
		t.Errorf("expected nextPlayerID to advance to 9, got %d", store.nextPlayerID)
	}
}

// TestStorage_DuplicateIDDetection verifies that duplicate IDs in stored data
// are detected, advance counter past the maximum, and prevent conflicting mutations.
func TestStorage_DuplicateIDDetection(t *testing.T) {
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	// Fixture replicating historical issue: IDs 1, 3, 4, 1
	fixture := `[
		{"id": 1, "name": "Samuel Chukwueze", "team": "Fulham", "country": "Nigeria"},
		{"id": 3, "name": "Ademola Lookman", "team": "PSG", "country": "Nigeria"},
		{"id": 4, "name": "Samuel Chukwueze", "team": "AC Milan", "country": "Nigeria"},
		{"id": 1, "name": "Samuel Chukwueze", "team": "AC Milan", "country": "Nigeria"}
	]`
	if err := os.WriteFile(playersFile, []byte(fixture), 0644); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	// Counter should be max ID (4) + 1 = 5
	if store.nextPlayerID != 5 {
		t.Errorf("expected nextPlayerID=5, got %d", store.nextPlayerID)
	}

	// Attempting to retrieve, update, or delete ambiguous ID 1 should return ErrAmbiguousID
	_, err = store.GetPlayer(1)
	if !errors.Is(err, ErrAmbiguousID) {
		t.Errorf("expected ErrAmbiguousID on GetPlayer(1), got: %v", err)
	}

	_, err = store.UpdatePlayer(1, UpdatePlayerRequest{
		Name:    "Updated",
		Team:    "Updated",
		Country: "Nigeria",
	})
	if !errors.Is(err, ErrAmbiguousID) {
		t.Errorf("expected ErrAmbiguousID on UpdatePlayer(1), got: %v", err)
	}

	err = store.DeletePlayer(1)
	if !errors.Is(err, ErrAmbiguousID) {
		t.Errorf("expected ErrAmbiguousID on DeletePlayer(1), got: %v", err)
	}

	// Non-duplicated ID 3 should still work smoothly without interference
	p3, err := store.GetPlayer(3)
	if err != nil {
		t.Errorf("expected GetPlayer(3) to succeed, got: %v", err)
	}
	if p3.Name != "Ademola Lookman" {
		t.Errorf("expected Ademola Lookman, got %s", p3.Name)
	}
}

// TestStorage_AtomicPersistence_RollbackOnFailure verifies that if disk writing fails,
// the in-memory state is NOT modified, preventing state drift.
func TestStorage_AtomicPersistence_RollbackOnFailure(t *testing.T) {
	tempDir := t.TempDir()
	// Set players file to a path inside a non-existent / read-only directory to force failure
	playersFile := filepath.Join(tempDir, "readonly_dir", "sub", "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	store, err := NewStore(filepath.Join(tempDir, "dummy_players.json"), teamsFile)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	// Intentionally point playersFile to an invalid read-only path
	store.playersFile = playersFile
	// Create a file at readonly_dir so MkdirAll fails when trying to create a dir through a regular file
	blockingFile := filepath.Join(tempDir, "readonly_dir")
	if err := os.WriteFile(blockingFile, []byte("blocker"), 0644); err != nil {
		t.Fatalf("failed to create blocker file: %v", err)
	}

	initialCount := len(store.ListPlayers(PlayerFilter{}))
	initialNextID := store.nextPlayerID

	_, err = store.CreatePlayer(CreatePlayerRequest{
		Name:    "Should Fail",
		Team:    "Fail FC",
		Country: "Nigeria",
	})
	if err == nil {
		t.Fatalf("expected write to fail, but it succeeded")
	}

	// Verify in-memory state was rolled back / untouched
	if len(store.ListPlayers(PlayerFilter{})) != initialCount {
		t.Errorf("in-memory slice was mutated despite persistence failure!")
	}
	if store.nextPlayerID != initialNextID {
		t.Errorf("nextPlayerID counter advanced despite persistence failure!")
	}
}

// TestStorage_CRUD_UnrelatedRecordsUntouched ensures updating or deleting one record
// does not affect any other records.
func TestStorage_CRUD_UnrelatedRecordsUntouched(t *testing.T) {
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	p1, _ := store.CreatePlayer(CreatePlayerRequest{Name: "P1", Team: "T1", Country: "Nigeria"})
	p2, _ := store.CreatePlayer(CreatePlayerRequest{Name: "P2", Team: "T2", Country: "Nigeria"})
	p3, _ := store.CreatePlayer(CreatePlayerRequest{Name: "P3", Team: "T3", Country: "Nigeria"})

	// Update P2
	updatedP2, err := store.UpdatePlayer(p2.ID, UpdatePlayerRequest{
		Name:    "P2-Updated",
		Team:    "T2-New",
		Country: "Nigeria",
	})
	if err != nil {
		t.Fatalf("UpdatePlayer failed: %v", err)
	}
	if updatedP2.Name != "P2-Updated" {
		t.Errorf("expected updated name, got %s", updatedP2.Name)
	}

	// Verify P1 and P3 are unchanged
	checkP1, _ := store.GetPlayer(p1.ID)
	if checkP1.Name != "P1" || checkP1.Team != "T1" {
		t.Errorf("P1 was inadvertently modified: %+v", checkP1)
	}
	checkP3, _ := store.GetPlayer(p3.ID)
	if checkP3.Name != "P3" || checkP3.Team != "T3" {
		t.Errorf("P3 was inadvertently modified: %+v", checkP3)
	}

	// Delete P2
	if err := store.DeletePlayer(p2.ID); err != nil {
		t.Fatalf("DeletePlayer failed: %v", err)
	}

	// Verify P1 and P3 still exist and P2 is gone
	if _, err := store.GetPlayer(p2.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for deleted P2, got %v", err)
	}
	checkP1After, err := store.GetPlayer(p1.ID)
	if err != nil || checkP1After.Name != "P1" {
		t.Errorf("P1 corrupted after P2 deletion: %+v", checkP1After)
	}
	checkP3After, err := store.GetPlayer(p3.ID)
	if err != nil || checkP3After.Name != "P3" {
		t.Errorf("P3 corrupted after P2 deletion: %+v", checkP3After)
	}
}

// TestStorage_ConcurrentOperations exercises concurrent read, write, and list
// operations across players and teams without data races or corruption.
func TestStorage_ConcurrentOperations(t *testing.T) {
	tempDir := t.TempDir()
	playersFile := filepath.Join(tempDir, "players.json")
	teamsFile := filepath.Join(tempDir, "teams.json")

	store, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	const numWorkers = 20
	var wg sync.WaitGroup

	errCh := make(chan error, numWorkers*4)

	// Concurrently create players
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := store.CreatePlayer(CreatePlayerRequest{
				Name:    fmt.Sprintf("Player-%d", idx),
				Team:    fmt.Sprintf("Team-%d", idx%5),
				Country: "Nigeria",
			})
			if err != nil {
				errCh <- fmt.Errorf("CreatePlayer %d failed: %w", idx, err)
			}
		}(i)
	}

	// Concurrently create teams
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := store.CreateTeam(CreateTeamRequest{
				Name:    fmt.Sprintf("Team-%d", idx),
				Country: "Nigeria",
			})
			if err != nil {
				errCh <- fmt.Errorf("CreateTeam %d failed: %w", idx, err)
			}
		}(i)
	}

	// Concurrently list players and teams
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = store.ListPlayers(PlayerFilter{})
			_ = store.ListTeams(TeamFilter{})
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent operation error: %v", err)
	}

	// Verify exact count of players and teams in memory
	players := store.ListPlayers(PlayerFilter{})
	teams := store.ListTeams(TeamFilter{})
	if len(players) != numWorkers {
		t.Errorf("expected %d players, got %d", numWorkers, len(players))
	}
	if len(teams) != numWorkers {
		t.Errorf("expected %d teams, got %d", numWorkers, len(teams))
	}

	// Verify IDs are all unique
	playerIDs := make(map[int]bool)
	for _, p := range players {
		if playerIDs[p.ID] {
			t.Errorf("duplicate player ID generated during concurrent creation: %d", p.ID)
		}
		playerIDs[p.ID] = true
	}

	teamIDs := make(map[int]bool)
	for _, tm := range teams {
		if teamIDs[tm.ID] {
			t.Errorf("duplicate team ID generated during concurrent creation: %d", tm.ID)
		}
		teamIDs[tm.ID] = true
	}

	// Reload store from disk and verify persistence matches memory
	reloadedStore, err := NewStore(playersFile, teamsFile)
	if err != nil {
		t.Fatalf("failed to reload store from disk: %v", err)
	}

	reloadedPlayers := reloadedStore.ListPlayers(PlayerFilter{})
	reloadedTeams := reloadedStore.ListTeams(TeamFilter{})
	if len(reloadedPlayers) != numWorkers {
		t.Errorf("persisted player count mismatch: expected %d, got %d", numWorkers, len(reloadedPlayers))
	}
	if len(reloadedTeams) != numWorkers {
		t.Errorf("persisted team count mismatch: expected %d, got %d", numWorkers, len(reloadedTeams))
	}
}
