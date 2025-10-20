package application

import (
	"context"
	"errors"
	"technical-test/internal/domain/players"
	"technical-test/internal/interfaces/dto"
)

type playerService struct {
	repo players.PlayerRepository

}

func NewPlayerService(repo players.PlayerRepository) players.PlayerService {
	return &playerService{repo: repo}
}

// CREATE PLAYER
func (s *playerService) CreatePlayer(ctx context.Context, req dto.CreatePlayerRequest) (*dto.PlayerResponse, error) {
	// Validasi nomor punggung unik per tim
	existingPlayers, err := s.repo.GetByTeam(req.TeamID)
	if err != nil {
		return nil, errors.New("gagal memeriksa pemain yang sudah ada")
	}

	for _, p := range existingPlayers {
		if p.Number == req.Number {
			return nil, errors.New("nomor punggung sudah digunakan dalam tim ini")
		}
	}

	player := players.Player{
		TeamID:   req.TeamID,
		Name:     req.Name,
		Height:   req.Height,
		Weight:   req.Weight,
		Position: req.Position,
		Number:   req.Number,
	}

	created, err := s.repo.Create(player)
	if err != nil {
		return nil, errors.New("gagal menambahkan pemain baru")
	}

	return &dto.PlayerResponse{
		ID:        created.ID,
		TeamID:    created.TeamID,
		Name:      created.Name,
		Height:    created.Height,
		Weight:    created.Weight,
		Position:  created.Position,
		Number:    created.Number,
		CreatedAt: created.CreatedAt,
		UpdatedAt: created.UpdatedAt,
	}, nil
}

// GET PLAYERS BY TEAM
func (s *playerService) GetPlayersByTeam(ctx context.Context, teamID uint) ([]dto.PlayerResponse, error) {
	playersData, err := s.repo.GetByTeam(teamID)
	if err != nil {
		return nil, errors.New("gagal mengambil daftar pemain")
	}

	var playerResponses []dto.PlayerResponse
	for _, p := range playersData {
		playerResponses = append(playerResponses, dto.PlayerResponse{
			ID:        p.ID,
			TeamID:    p.TeamID,
			Name:      p.Name,
			Height:    p.Height,
			Weight:    p.Weight,
			Position:  p.Position,
			Number:    p.Number,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		})
	}

	return playerResponses, nil
}

// UPDATE PLAYER
func (s *playerService) UpdatePlayer(ctx context.Context, id uint, req dto.CreatePlayerRequest) (*dto.PlayerResponse, error) {
	// Ambil semua pemain dalam tim yang sama untuk validasi nomor
	existingPlayers, err := s.repo.GetByTeam(req.TeamID)
	if err != nil {
		return nil, errors.New("gagal memeriksa pemain yang sudah ada")
	}

	for _, p := range existingPlayers {
		if p.Number == req.Number && p.ID != id {
			return nil, errors.New("nomor punggung sudah digunakan oleh pemain lain dalam tim ini")
		}
	}

	player := players.Player{
		ID:       id,
		TeamID:   req.TeamID,
		Name:     req.Name,
		Height:   req.Height,
		Weight:   req.Weight,
		Position: req.Position,
		Number:   req.Number,
	}

	updated, err := s.repo.Update(player)
	if err != nil {
		return nil, errors.New("gagal memperbarui data pemain")
	}

	return &dto.PlayerResponse{
		ID:        updated.ID,
		TeamID:    updated.TeamID,
		Name:      updated.Name,
		Height:    updated.Height,
		Weight:    updated.Weight,
		Position:  updated.Position,
		Number:    updated.Number,
		CreatedAt: updated.CreatedAt,
		UpdatedAt: updated.UpdatedAt,
	}, nil
}

// DELETE PLAYER
func (s *playerService) DeletePlayer(id uint) error {
	err := s.repo.Delete(id)
	if err != nil {
		return errors.New("gagal menghapus pemain")
	}
	return nil
}