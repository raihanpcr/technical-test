package routes

import (
	handler "technical-test/internal/interfaces/http"
	"technical-test/internal/middleware"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func RegisterPlayerRoutes(r *gin.RouterGroup, handler *handler.PlayerHandler, JWTManager *jwt.Manager) {

	auth := middleware.AuthMiddleware(JWTManager)

	teamRoutes := r.Group("/players")
	{
		teamRoutes.GET("/team/:team_id", handler.GetPlayersByTeam)
		teamRoutes.POST("", auth, handler.CreatePlayer)
		teamRoutes.PUT("/:id", auth, handler.UpdatePlayer)
		teamRoutes.DELETE("/:id", auth, handler.DeletePlayer)
	}
}