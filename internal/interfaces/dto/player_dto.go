package dto

import "time"

type CreatePlayerRequest struct {
	TeamID   uint   `json:"team_id" validate:"required"`
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Height   int    `json:"height" validate:"required,gt=0"`
	Weight   int    `json:"weight" validate:"required,gt=0"`
	Position string `json:"position" validate:"required,min=2,max=50"`
	Number   int    `json:"number" validate:"required,gt=0"`
}

type PlayerResponse struct {
	ID        uint      `json:"id"`
	TeamID    uint      `json:"team_id"`
	Name      string    `json:"name"`
	Height    int       `json:"height"`
	Weight    int       `json:"weight"`
	Position  string    `json:"position"`
	Number    int       `json:"number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}