package dto

import "time"

type TeamCreateRequest struct {
	Name      string    `json:"name" validate:"required" example:"Manchester United"`
	FoundedYear int     `json:"founded_year" validate:"required" example:"1878"`
	Address   string    `json:"address" validate:"required" example:"Old Trafford, Old Trafford, Manchester, United Kingdom, M14 9PL"`
	City      string    `json:"city" validate:"required" example:"Manchester"`
	CreatedAt time.Time `json:"created_at" example:"2022-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2022-01-01T00:00:00Z"`
}

type TeamResponse struct {
	ID        	uint      `json:"id" validate:"required" example:"1"`
	Name      	string    `json:"name" validate:"required" example:"Manchester United"`
	FoundedYear int     `json:"founded_year" validate:"required" example:"1878"`
	Address   	string    `json:"address" validate:"required" example:"Old Trafford, Old Trafford, Manchester, United Kingdom, M14 9PL"`
	City      	string    `json:"city" validate:"required" example:"Manchester"`
	CreatedAt 	time.Time `json:"created_at" example:"2022-01-01T00:00:00Z"`
	UpdatedAt 	time.Time `json:"updated_at" example:"2022-01-01T00:00:00Z"`
}