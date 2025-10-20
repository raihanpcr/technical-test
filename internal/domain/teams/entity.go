package teams

import (
	"technical-test/internal/domain/players"
	"time"

	"gorm.io/gorm"
)

type Team struct {
	ID          uint             `gorm:"primaryKey" json:"id"`
	Name        string           `gorm:"size:100;not null" json:"name"`
	FoundedYear int              `gorm:"not null" json:"founded_year"`
	Address     string           `gorm:"size:255" json:"address"`
	City        string           `gorm:"size:100" json:"city"`
	Players     []players.Player `gorm:"foreignKey:TeamID;constraint:OnDelete:CASCADE" json:"players,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	DeletedAt   gorm.DeletedAt   `gorm:"index" json:"deleted_at,omitempty"`
}