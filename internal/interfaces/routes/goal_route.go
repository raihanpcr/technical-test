package routes

import (
	"technical-test/internal/interfaces/http"
	"technical-test/internal/middleware"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func RegisterGoalRoutes(r *gin.RouterGroup, handler *http.GoalHandler, JWTManager *jwt.Manager) {
	
	auth := middleware.AuthMiddleware(JWTManager)
	goals := r.Group("/goals")
	{
		goals.GET("/match/:match_id", handler.GetByMatchID)
		goals.POST("", auth, handler.Create)
		goals.DELETE("/:id", auth, handler.Delete)
	}
}