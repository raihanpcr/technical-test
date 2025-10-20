package repository

import (
	"technical-test/internal/domain/players"

	"gorm.io/gorm"
)

type playerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) players.PlayerRepository {
	return &playerRepository{db}
}

func (r *playerRepository) Create(player players.Player) (players.Player, error) {
	err := r.db.Create(&player).Error
	return player, err
}

func (r *playerRepository) GetByTeam(teamID uint) ([]players.Player, error) {
	var playerList []players.Player
	err := r.db.Where("team_id = ?", teamID).Find(&playerList).Error
	return playerList, err
}

func (r *playerRepository) Update(player players.Player) (players.Player, error) {
	err := r.db.Save(&player).Error
	return player, err
}

func (r *playerRepository) Delete(id uint) error {
	err := r.db.Delete(&players.Player{}, id).Error
	return err
}