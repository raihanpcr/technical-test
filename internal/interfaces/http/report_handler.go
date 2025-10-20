package http

import (
	"net/http"
	"strconv"
	"technical-test/internal/domain/match_reports"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	Service match_reports.ReportService
}

func NewReportHandler(service match_reports.ReportService) *ReportHandler {
	return &ReportHandler{Service: service}
}

// === GET /reports/match/:id ===
func (h *ReportHandler) GetMatchReport(c *gin.Context) {
	matchIDStr := c.Param("id")
	matchID, err := strconv.Atoi(matchIDStr)
	if err != nil {
		jsonResponse(c, http.StatusBadRequest, "invalid match id", nil)
		return
	}

	ctx := c.Request.Context()

	report, err := h.Service.GetMatchReport(ctx,uint(matchID))
	if err != nil {
		jsonResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	jsonResponse(c, http.StatusOK, "Get match report success", report)
}