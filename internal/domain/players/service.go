package players

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type PlayerService interface {
	CreatePlayer(ctx context.Context, req dto.CreatePlayerRequest) (*dto.PlayerResponse, error)
	GetPlayersByTeam(ctx context.Context, teamID uint) ([]dto.PlayerResponse, error)
	UpdatePlayer(ctx context.Context, id uint, req dto.CreatePlayerRequest) (*dto.PlayerResponse, error)
	DeletePlayer(id uint) error
}