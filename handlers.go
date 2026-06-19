package main

import (
    "net/http"
	"encoding/json"
	"strconv"
)

func playersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode(players)
		return
	}
	if r.Method == http.MethodPost {
		var newPlayer Player
		err := json.NewDecoder(r.Body) .Decode(&newPlayer)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		newPlayer.ID = nextPlayerID
		nextPlayerID++
		players = append(players, newPlayer)
		saveData("players.json", players)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(players)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func teamsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		json.NewEncoder(w) .Encode(teams)
		return
	}

	if r.Method == http.MethodPost {
		var newTeam Team
		err := json.NewDecoder(r.Body) .Decode(&newTeam)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		newTeam.ID = nextTeamID
		nextTeamID++
		teams = append(teams, newTeam)
		saveData("teams.json", teams)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(teams)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func deletePlayerHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    idStr := r.URL.Path[len("/players/"):]
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "Invalid ID", http.StatusBadRequest)
        return
    }

    for i, p := range players {
        if p.ID == id {
            players = append(players[:i], players[i+1:]...)
            saveData("players.json", players)
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode(map[string]string{"message": "Player deleted"})
            return
        }
    }

    http.Error(w, "Player not found", http.StatusNotFound)
}

func updatePlayerHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    idStr := r.URL.Path[len("/players/"):]
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "Invalid ID", http.StatusBadRequest)
        return
    }

    var updated Player
    err = json.NewDecoder(r.Body).Decode(&updated)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    for i, p := range players {
        if p.ID == id {
            updated.ID = p.ID
            players[i] = updated
            saveData("players.json", players)
            json.NewEncoder(w).Encode(players[i])
            return
        }
    }

    http.Error(w, "Player not found", http.StatusNotFound)
}