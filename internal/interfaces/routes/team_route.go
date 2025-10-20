package routes

import (
	handler "technical-test/internal/interfaces/http"
	"technical-test/internal/middleware"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func RegisterTeamRoutes(r *gin.RouterGroup, handler *handler.TeamHandler, JWTManager *jwt.Manager) {

	auth := middleware.AuthMiddleware(JWTManager)

	teamRoutes := r.Group("/teams")
	{
		
		teamRoutes.GET("", handler.GetAllTeams)
		teamRoutes.GET("/:id", handler.GetTeamByID)

		teamRoutes.POST("", auth, handler.CreateTeam)
		teamRoutes.PUT("/:id", auth, handler.UpdateTeam)
		teamRoutes.DELETE("/:id", auth, handler.DeleteTeam)
	}
}