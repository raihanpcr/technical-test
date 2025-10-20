package matchs

import (
	"technical-test/internal/domain/goals"
	"technical-test/internal/domain/teams"
	"time"

	"gorm.io/gorm"
)

type Match struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	MatchDate    time.Time `gorm:"type:date;not null" json:"match_date"`
	MatchTime    string    `gorm:"type:varchar(10);not null" json:"match_time"`
	HomeTeamID   uint      `gorm:"not null" json:"home_team_id"`
	AwayTeamID   uint      `gorm:"not null" json:"away_team_id"`
	Status       string    `gorm:"type:varchar(20);default:'Scheduled';check:status IN ('Scheduled','Finished')" json:"status"`
	HomeScore    *int      `json:"home_score,omitempty"`
	AwayScore    *int      `json:"away_score,omitempty"`
	HomeTeam     teams.Team      `gorm:"foreignKey:HomeTeamID;constraint:OnDelete:CASCADE" json:"home_team"`
	AwayTeam     teams.Team      `gorm:"foreignKey:AwayTeamID;constraint:OnDelete:CASCADE" json:"away_team"`
	Goals        []goals.Goal `gorm:"foreignKey:MatchID;constraint:OnDelete:CASCADE" json:"goals,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
