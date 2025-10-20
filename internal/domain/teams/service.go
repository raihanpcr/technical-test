package teams

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type TeamService interface {
	GetAll(ctx context.Context) ([]dto.TeamResponse, error)
	Create(ctx context.Context, req dto.TeamCreateRequest) (*dto.TeamResponse, error)
	GetByID(ctx context.Context, id uint) (*dto.TeamResponse, error)
	Update(ctx context.Context, id uint, req dto.TeamCreateRequest) (*dto.TeamResponse, error)
	Delete(id uint) error
}