package repository

import (
	"technical-test/internal/domain/matchs"

	"gorm.io/gorm"
)

type matchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) matchs.MatchRepository {
	return &matchRepository{db: db}
}

func (r *matchRepository) Create(match matchs.Match) (matchs.Match, error) {
	err := r.db.Create(&match).Error
	return match, err
}

func (r *matchRepository) GetAll() ([]matchs.Match, error) {
	var matches []matchs.Match
	err := r.db.Preload("HomeTeam").Preload("AwayTeam").Find(&matches).Error
	return matches, err
}

func (r *matchRepository) GetByID(id uint) (matchs.Match, error) {
	var match matchs.Match
	err := r.db.Preload("HomeTeam").Preload("AwayTeam").Preload("Goals.Player", func(db *gorm.DB) *gorm.DB {
			return db.Joins("LEFT JOIN teams ON teams.id = players.team_id").
				Select("players.*, teams.name as team_name")
		}).First(&match, id).Error
	return match, err
}

func (r *matchRepository) Update(match matchs.Match) (matchs.Match, error) {
	err := r.db.Save(&match).Error
	return match, err
}

func (r *matchRepository) Delete(id uint) error {
	return r.db.Delete(&matchs.Match{}, id).Error
}