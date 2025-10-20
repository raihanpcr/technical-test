package dto

import "time"

type CreateGoalRequest struct {
	MatchID  uint `json:"match_id" validate:"required,gt=0"`
	PlayerID uint `json:"player_id" validate:"required,gt=0"`
	Minute   int  `json:"minute" validate:"required,gt=0"`
}

type GoalResponse struct {
	ID         uint      `json:"id"`
	MatchID    uint      `json:"match_id"`
	PlayerID   uint      `json:"player_id"`
	PlayerName string    `json:"player_name"`
	Minute     int       `json:"minute"`
	CreatedAt  time.Time `json:"created_at"`
}