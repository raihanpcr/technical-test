package match_reports

import (
	"time"

	"gorm.io/gorm"
)

type MatchReport struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	MatchID           uint      `gorm:"not null;uniqueIndex" json:"match_id"`
	HomeScore         int       `gorm:"not null" json:"home_score"`
	AwayScore         int       `gorm:"not null" json:"away_score"`
	Status            string    `gorm:"size:50;not null" json:"status"`
	TopScorerPlayerID uint      `gorm:"not null" json:"top_scorer_player_id"`
	HomeWinTotal      int       `gorm:"not null" json:"home_win_total"`
	AwayWinTotal      int       `gorm:"not null" json:"away_win_total"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt    	time.Time `json:"updated_at"`
	DeletedAt 		gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
