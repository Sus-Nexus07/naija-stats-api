package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Server running on port 8080")
	loadData("teams.json", &teams)
	loadData("players.json", &players)

	http.HandleFunc("/players", playersHandler)
	http.HandleFunc("/teams", teamsHandler)
	http.HandleFunc("/players/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletePlayerHandler(w, r)
		} else if r.Method == http.MethodPut {
			updatePlayerHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.ListenAndServe(":8080", nil)
}
