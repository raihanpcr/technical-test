package match_reports

import (
	"context"
	"technical-test/internal/interfaces/dto"
)

type ReportService interface {
	GetMatchReport(ctx context.Context, matchID uint) (*dto.MatchReportResponse, error)
}