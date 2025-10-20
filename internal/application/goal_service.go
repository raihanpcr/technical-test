package application

import (
	"context"
	"errors"
	"fmt"
	"technical-test/internal/domain/goals"
	"technical-test/internal/interfaces/dto"
)

type goalService struct {
	repo goals.GoalRepository
}

func NewGoalService(repo goals.GoalRepository) goals.GoalService {
	return &goalService{repo: repo}
}

//  CREATE GOAL
func (s *goalService) Create(ctx context.Context, req dto.CreateGoalRequest) (*dto.GoalResponse, error) {
	if req.Minute <= 0 {
		return nil, errors.New("menit gol harus lebih dari 0")
	}

	goal := goals.Goal{
		MatchID:  req.MatchID,
		PlayerID: req.PlayerID,
		Minute:   req.Minute,
	}

	created, err := s.repo.Create(goal)
	if err != nil {
		return nil, fmt.Errorf("gagal menambahkan goal: %v", err)
	}

	return &dto.GoalResponse{
		ID:         created.ID,
		MatchID:    created.MatchID,
		PlayerID:   created.PlayerID,
		PlayerName: created.Player.Name,
		Minute:     created.Minute,
		CreatedAt:  created.CreatedAt,
	}, nil
}

// === GET BY MATCH ID ===
func (s *goalService) GetByMatchID(ctx context.Context, matchID uint) ([]dto.GoalResponse, error) {
	goalsData, err := s.repo.GetByMatchID(matchID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data goal: %v", err)
	}

	var responses []dto.GoalResponse
	for _, g := range goalsData {
		responses = append(responses, dto.GoalResponse{
			ID:         g.ID,
			MatchID:    g.MatchID,
			PlayerID:   g.PlayerID,
			PlayerName: g.Player.Name,
			Minute:     g.Minute,
			CreatedAt:  g.CreatedAt,
		})
	}
	return responses, nil
}

// === DELETE GOAL ===
func (s *goalService) Delete(ctx context.Context, id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("gagal menghapus goal: %v", err)
	}
	return nil
}