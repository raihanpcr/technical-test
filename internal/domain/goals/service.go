package goals

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type GoalService interface {
	Create(ctx context.Context, req dto.CreateGoalRequest) (*dto.GoalResponse, error)
	GetByMatchID(ctx context.Context, matchID uint) ([]dto.GoalResponse, error)
	Delete(ctx context.Context, id uint) error
}