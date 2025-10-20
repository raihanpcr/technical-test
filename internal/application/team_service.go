package application

import (
	"context"
	"errors"
	"technical-test/internal/domain/teams"
	"technical-test/internal/interfaces/dto"
)

type teamService struct {
	repo teams.TeamRepository
}

func NewTeamService(repo teams.TeamRepository) teams.TeamService {
	return &teamService{repo: repo}
}

func (s *teamService) GetAll(ctx context.Context) ([]dto.TeamResponse, error){

	teams, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	
	var responses []dto.TeamResponse
	for _, team := range teams {
		responses = append(responses, dto.TeamResponse{
			ID: team.ID,
			Name: team.Name,
			FoundedYear: team.FoundedYear,
			Address: team.Address,
			City: team.City,
			CreatedAt: team.CreatedAt,
			UpdatedAt: team.UpdatedAt,
		})
	}
	return responses, nil
}

func (s *teamService) Create(ctx context.Context, req dto.TeamCreateRequest) (*dto.TeamResponse, error){

	team := teams.Team{
		Name: req.Name,
		FoundedYear: req.FoundedYear,
		Address: req.Address,
		City: req.City,
	}

	team, err := s.repo.Create(team)
	if err != nil {
		return nil, errors.New("failed to create team")
	}

	return &dto.TeamResponse{
		ID: team.ID,
		Name: team.Name,
		FoundedYear: team.FoundedYear,
		Address: team.Address,
		City: team.City,
		CreatedAt: team.CreatedAt,
		UpdatedAt: team.UpdatedAt,
	}, nil
}

func (s *teamService) GetByID(ctx context.Context, id uint) (*dto.TeamResponse, error) {
	
	team, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("team not found")
	}

	return &dto.TeamResponse{
		ID: team.ID,
		Name: team.Name,
		FoundedYear: team.FoundedYear,
		Address: team.Address,
		City: team.City,
		CreatedAt: team.CreatedAt,
		UpdatedAt: team.UpdatedAt,
	}, nil
}

func (s *teamService) Update(ctx context.Context, id uint, req dto.TeamCreateRequest) (*dto.TeamResponse, error) {
	
	team, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errors.New("team not found")
	}

	if req.Name != "" {
		team.Name = req.Name
	}
	if req.FoundedYear != 0 {
		team.FoundedYear = req.FoundedYear
	}
	if req.Address != "" {
		team.Address = req.Address
	}
	if req.City != "" {
		team.City = req.City
	}

	team, err = s.repo.Update(team)
	if err != nil {
		return nil, errors.New("failed to update team")
	}

	return &dto.TeamResponse{
		ID: team.ID,
		Name: team.Name,
		FoundedYear: team.FoundedYear,
		Address: team.Address,
		City: team.City,
		CreatedAt: team.CreatedAt,
		UpdatedAt: team.UpdatedAt,
	}, nil
}

func (s *teamService) Delete(id uint) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return errors.New("team not found")
	}
	
	return s.repo.Delete(id)
}