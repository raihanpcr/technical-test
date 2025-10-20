package application

import (
	"context"
	"errors"
	"technical-test/internal/domain/matchs"
	"technical-test/internal/domain/teams"
	"technical-test/internal/interfaces/dto"
)

type matchService struct {
	repo matchs.MatchRepository
	teamRepo teams.TeamRepository
}

func NewMatchService(repo matchs.MatchRepository, teamRepo teams.TeamRepository) matchs.MatchService {
	return &matchService{repo: repo, teamRepo: teamRepo}
}

// CREATE
func (s *matchService) Create(ctx context.Context, req dto.CreateMatchRequest) (*dto.MatchResponse, error) {
	if req.HomeTeamID == req.AwayTeamID {
		return nil, errors.New("home team dan away team tidak boleh sama")
	}

	homeTeam, err := s.teamRepo.GetByID(req.HomeTeamID)
	if err != nil {
		return nil, errors.New("tim home dengan ID tidak ditemukan")
	}
	if homeTeam.ID == 0 {
		return nil, errors.New("tim home dengan ID tidak ditemukan")
	}

	// === Cek apakah tim away ada ===
	awayTeam, err := s.teamRepo.GetByID(req.AwayTeamID)
	if err != nil {
		return nil, errors.New("tim away dengan ID tidak ditemukan")
	}
	if awayTeam.ID == 0 {
		return nil, errors.New("tim away dengan ID tidak ditemukan")
	}

	match:= matchs.Match{
		MatchDate:  req.MatchDate,
		MatchTime:  req.MatchTime,
		HomeTeamID: req.HomeTeamID,
		AwayTeamID: req.AwayTeamID,
		Status:     "Scheduled",
	}

	created, err := s.repo.Create(match)
	if err != nil {
		return nil, err
	}

	return &dto.MatchResponse{
		ID:         created.ID,
		MatchDate:  created.MatchDate,
		MatchTime:  created.MatchTime,
		Status:     created.Status,
		HomeTeamID: created.HomeTeamID,
		AwayTeamID: created.AwayTeamID,
		CreatedAt:  created.CreatedAt,
		UpdatedAt:  created.UpdatedAt,
	}, nil
}

// GET ALL
func (s *matchService) GetAll(ctx context.Context,) ([]dto.MatchResponse, error) {
	matches, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []dto.MatchResponse
	for _, m := range matches {
		var goals []dto.GoalResponse
		for _, g := range m.Goals {
			goals = append(goals, dto.GoalResponse{
				ID:         g.ID,
				PlayerID:   g.PlayerID,
				PlayerName: g.Player.Name,
				Minute:     g.Minute,
				CreatedAt:  g.CreatedAt,
			})
		}

		responses = append(responses, dto.MatchResponse{
			ID:         m.ID,
			MatchDate:  m.MatchDate,
			MatchTime:  m.MatchTime,
			Status:     m.Status,
			HomeScore:  m.HomeScore,
			AwayScore:  m.AwayScore,
			HomeTeamID: m.HomeTeamID,
			AwayTeamID: m.AwayTeamID,
			Goals:      goals,
			CreatedAt:  m.CreatedAt,
			UpdatedAt:  m.UpdatedAt,
		})
	}

	return responses, nil
}

// GET BY ID
func (s *matchService) GetByID(ctx context.Context, id uint) (*dto.MatchResponse, error) {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	var goals []dto.GoalResponse
	for _, g := range m.Goals {
		goals = append(goals, dto.GoalResponse{
			ID:         g.ID,
			PlayerID:   g.PlayerID,
			PlayerName: g.Player.Name,
			Minute:     g.Minute,
			CreatedAt:  g.CreatedAt,
		})
	}

	return &dto.MatchResponse{
		ID:         m.ID,
		MatchDate:  m.MatchDate,
		MatchTime:  m.MatchTime,
		Status:     m.Status,
		HomeScore:  m.HomeScore,
		AwayScore:  m.AwayScore,
		HomeTeamID: m.HomeTeamID,
		AwayTeamID: m.AwayTeamID,
		Goals:      goals,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}, nil
}

// UPDATE
func (s *matchService) Update(ctx context.Context, id uint, req dto.CreateMatchRequest) (*dto.MatchResponse, error) {
	if req.HomeTeamID == req.AwayTeamID {
		return nil, errors.New("home team dan away team tidak boleh sama")
	}

	match, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("pertandingan tidak ditemukan")
	}

	match.MatchDate = req.MatchDate
	match.MatchTime = req.MatchTime
	match.HomeTeamID = req.HomeTeamID
	match.AwayTeamID = req.AwayTeamID

	updated, err := s.repo.Update(match)
	if err != nil {
		return nil, err
	}

	return &dto.MatchResponse{
		ID:         updated.ID,
		MatchDate:  updated.MatchDate,
		MatchTime:  updated.MatchTime,
		Status:     updated.Status,
		HomeScore:  updated.HomeScore,
		AwayScore:  updated.AwayScore,
		HomeTeamID: updated.HomeTeamID,
		AwayTeamID: updated.AwayTeamID,
		CreatedAt:  updated.CreatedAt,
		UpdatedAt:  updated.UpdatedAt,
	}, nil
}

// DELETE
func (s *matchService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(id)
}