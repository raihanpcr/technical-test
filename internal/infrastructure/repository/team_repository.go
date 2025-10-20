package repository

import (
	"technical-test/internal/domain/teams"

	"gorm.io/gorm"
)

type teamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) teams.TeamRepository {
	return &teamRepository{db}
}

func (r *teamRepository) GetAll() ([]teams.Team, error) {
	var teams []teams.Team
	err := r.db.Find(&teams).Error
	return teams, err
}

func (r *teamRepository) Create(team teams.Team) (teams.Team, error) {
	err := r.db.Create(&team).Error
	return team, err
}

func (r *teamRepository) GetByID(id uint) (teams.Team, error) {
	var team teams.Team
	err := r.db.First(&team, id).Error
	return team, err
}

func (r *teamRepository) Update(team teams.Team) (teams.Team, error) {
	err := r.db.Save(&team).Error
	return team, err
}

func (r *teamRepository) Delete(id uint) error {
	err := r.db.Delete(&teams.Team{}, id).Error
	return err
}