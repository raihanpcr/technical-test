package routes

import (
	"technical-test/internal/interfaces/http"

	"github.com/gin-gonic/gin"
)

func RegisterReportRoutes(r *gin.RouterGroup, handler *http.ReportHandler) {
	report := r.Group("/reports")
	{
		report.GET("/match/:id", handler.GetMatchReport)
	}
}