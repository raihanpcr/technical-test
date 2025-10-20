package dto

import "time"

// === REQUEST ===
type CreateMatchRequest struct {
	MatchDate  time.Time `json:"match_date" validate:"required"`
	MatchTime  string    `json:"match_time" validate:"required"`
	HomeTeamID uint      `json:"home_team_id" validate:"required,gt=0"`
	AwayTeamID uint      `json:"away_team_id" validate:"required,gt=0,nefield=HomeTeamID"`
}

// === RESPONSE ===
type MatchResponse struct {
	ID         uint           `json:"id"`
	MatchDate  time.Time      `json:"match_date"`
	MatchTime  string         `json:"match_time"`
	Status     string         `json:"status"`
	HomeScore  *int           `json:"home_score,omitempty"`
	AwayScore  *int           `json:"away_score,omitempty"`
	HomeTeamID uint           `json:"home_team_id"`
	AwayTeamID uint           `json:"away_team_id"`
	Goals      []GoalResponse `json:"goals,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type GoalInReport struct {
	ID         uint      `json:"id"`
	Minute     int       `json:"minute"`
	PlayerID   uint      `json:"player_id"`
	PlayerName string    `json:"player_name"`
	TeamName   string    `json:"team_name"`
	CreatedAt  time.Time `json:"created_at"`
}

type MatchReportResponse struct {
	MatchID          uint      `json:"match_id"`
	MatchDate        time.Time `json:"match_date"`
	MatchTime        string    `json:"match_time"`
	HomeTeamName     string    `json:"home_team_name"`
	AwayTeamName     string    `json:"away_team_name"`
	HomeScore        int       `json:"home_score"`
	AwayScore        int       `json:"away_score"`
	StatusResult     string    `json:"status_result"`
	TopScorerName    string    `json:"top_scorer_name"`
	TopScorerGoals   int       `json:"top_scorer_goals"`
	HomeTotalWins    int       `json:"home_total_wins"`
	AwayTotalWins    int       `json:"away_total_wins"`
	Goals            []GoalInReport `json:"goals"`
}
