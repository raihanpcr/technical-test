package goals

import (
	"technical-test/internal/domain/players"
	"time"

	"gorm.io/gorm"
)

type Goal struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	MatchID   uint           `gorm:"not null;index" json:"match_id"`
	PlayerID  uint           `gorm:"not null;index" json:"player_id"`
	Minute    int            `gorm:"not null" json:"minute"`
	Player    players.Player `gorm:"foreignKey:PlayerID;constraint:OnDelete:CASCADE" json:"player"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
