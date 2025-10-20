package repository

import (
	"technical-test/internal/domain/goals"

	"gorm.io/gorm"
)

type goalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) goals.GoalRepository {
	return &goalRepository{db: db}
}

func (r *goalRepository) Create(goal goals.Goal) (goals.Goal, error) {
	err := r.db.Create(&goal).Error
	return goal, err
}

func (r *goalRepository) GetByMatchID(matchID uint) ([]goals.Goal, error) {
	var goalsList []goals.Goal
	err := r.db.Preload("Player").Where("match_id = ?", matchID).Find(&goalsList).Error
	return goalsList, err
}

func (r *goalRepository) Delete(id uint) error {
	return r.db.Delete(&goals.Goal{}, id).Error
}