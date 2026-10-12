package main

import "errors"

// Standard domain errors used across storage and handlers.
var (
	ErrNotFound              = errors.New("record not found")
	ErrAmbiguousID           = errors.New("duplicate record IDs detected")
	ErrRequestEntityTooLarge = errors.New("request entity too large: body exceeds 1 MiB limit")
)

// Team represents a football club.
type Team struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country"`
}

// Player represents a football player.
type Player struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Team    string `json:"team"`
	Country string `json:"country"`
}

// CreatePlayerRequest defines the payload for creating a player.
type CreatePlayerRequest struct {
	Name    string `json:"name"`
	Team    string `json:"team"`
	Country string `json:"country"`
}

// UpdatePlayerRequest defines the payload for updating a player.
type UpdatePlayerRequest struct {
	Name    string `json:"name"`
	Team    string `json:"team"`
	Country string `json:"country"`
}

// CreateTeamRequest defines the payload for creating a team.
type CreateTeamRequest struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

// UpdateTeamRequest defines the payload for updating a team.
type UpdateTeamRequest struct {
	Name    string `json:"name"`
	Country string `json:"country"`
}

// PaginatedResponse wraps a slice of items with pagination metadata.
type PaginatedResponse[T any] struct {
	Data       []T `json:"data"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
