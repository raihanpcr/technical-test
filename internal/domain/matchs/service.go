package matchs

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type MatchService interface {
	Create(ctx context.Context, req dto.CreateMatchRequest) (*dto.MatchResponse, error)
	GetAll(ctx context.Context) ([]dto.MatchResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.MatchResponse, error)
	Update(ctx context.Context, id uint, req dto.CreateMatchRequest) (*dto.MatchResponse, error)
	Delete(ctx context.Context, id uint) error
}