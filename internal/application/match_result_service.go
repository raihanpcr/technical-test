package application

import (
	"context"
	"fmt"
	"technical-test/internal/domain/match_reports"
	"technical-test/internal/domain/matchs"
	"technical-test/internal/domain/teams"
	"technical-test/internal/interfaces/dto"
)

type reportService struct {
	matchRepo matchs.MatchRepository
	teamRepo  teams.TeamRepository
}

func NewReportService(matchRepo matchs.MatchRepository, teamRepo  teams.TeamRepository) match_reports.ReportService {
	return &reportService{matchRepo: matchRepo, teamRepo: teamRepo}
}

// === Generate Match Report ===
func (s *reportService) GetMatchReport(ctx context.Context, matchID uint) (*dto.MatchReportResponse, error) {
	// Ambil data pertandingan lengkap
	match, err := s.matchRepo.GetByID(matchID)
	if err != nil {
		return nil, fmt.Errorf("pertandingan tidak ditemukan")
	}

	homeScore := 0
	awayScore := 0
	playerGoals := make(map[string]int)

	var goalDetails []dto.GoalInReport

	for _, g := range match.Goals {
		playerGoals[g.Player.Name]++

		// Ambil nama tim berdasarkan TeamID
		team, _ := s.teamRepo.GetByID(g.Player.TeamID)
		teamName := team.Name

		// Hitung skor berdasarkan tim pemain
		switch g.Player.TeamID {
			case match.HomeTeamID:
				homeScore++
			case match.AwayTeamID:
				awayScore++
		}

		// Tambahkan detail goal
		goalDetails = append(goalDetails, dto.GoalInReport{
			ID:         g.ID,
			Minute:     g.Minute,
			PlayerID:   g.PlayerID,
			PlayerName: g.Player.Name,
			TeamName:   teamName,
			CreatedAt:  g.CreatedAt,
		})
	}

	// Tentukan status hasil pertandingan
	status := "Draw"
	if homeScore > awayScore {
		status = "Home Win"
	} else if awayScore > homeScore {
		status = "Away Win"
	}

	// Cari top scorer di pertandingan ini
	var topScorerName string
	var topGoals int
	for name, goals := range playerGoals {
		if goals > topGoals {
			topGoals = goals
			topScorerName = name
		}
	}

	// Hitung total kemenangan historis (tim home & away)
	allMatches, _ := s.matchRepo.GetAll()

	homeWins := 0
	awayWins := 0
	for _, m := range allMatches {
		if m.Status != "Finished" {
			continue
		}

		hScore := 0
		aScore := 0
		for _, g := range m.Goals {
			if g.Player.TeamID == m.HomeTeamID {
				hScore++
			} else if g.Player.TeamID == m.AwayTeamID {
				aScore++
			}
		}

		if hScore > aScore && m.HomeTeamID == match.HomeTeamID {
			homeWins++
		}
		if aScore > hScore && m.AwayTeamID == match.AwayTeamID {
			awayWins++
		}
	}

	// Return hasil laporan
	return &dto.MatchReportResponse{
		MatchID:        match.ID,
		MatchDate:      match.MatchDate,
		MatchTime:      match.MatchTime,
		HomeTeamName:   match.HomeTeam.Name,
		AwayTeamName:   match.AwayTeam.Name,
		HomeScore:      homeScore,
		AwayScore:      awayScore,
		StatusResult:   status,
		TopScorerName:  topScorerName,
		TopScorerGoals: topGoals,
		HomeTotalWins:  homeWins,
		AwayTotalWins:  awayWins,
		Goals:          goalDetails,
	}, nil
}
