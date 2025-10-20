package players

import (
	"time"

	"gorm.io/gorm"
)

type Player struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	TeamID    uint           `gorm:"not null;index" json:"team_id"`
	Name      string         `gorm:"size:100;not null" json:"name"`
	Height    int            `gorm:"not null" json:"height"`
	Weight    int            `gorm:"not null" json:"weight"`
	Position  string         `gorm:"size:50;not null" json:"position"` // e.g. "Penyerang"
	Number    int            `gorm:"not null" json:"number"`           // Nomor punggung unik per tim
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
