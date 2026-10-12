package main

var nextPlayerID = 1
var nextTeamID = 1

type Team struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
}

type Player struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Team    string `json:"team"`
	Country string `json:"country"`
}

var players = []Player{
	{ID: 1, Name: "Victor Osimhen", Team: "Napoli", Country: "Nigeria"},
	{ID: 2, Name: "Ademola Lookman", Team: "Atalanta", Country: "Nigeria"},
}

var teams = []Team{
	{ID: 1, Name: "Arsenal", Country: "England"},
	{ID: 2, Name: "Enyimba", Country: "Nigeria"},
	{ID: 3, Name: "Wydad AC", Country: "Morocco"},
}
