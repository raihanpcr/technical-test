package routes

import (
	"technical-test/internal/interfaces/http"
	"technical-test/internal/middleware"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func RegisterMatchRoutes(r *gin.RouterGroup, handler *http.MatchHandler, JWTManager *jwt.Manager) {
	auth := middleware.AuthMiddleware(JWTManager)
	
	match := r.Group("/matches")
	{
		match.GET("/", handler.GetAll)
		match.GET("/:id", handler.GetByID)
		match.POST("/", auth, handler.Create)
		match.PUT("/:id", auth, handler.Update)
		match.DELETE("/:id", auth, handler.Delete)
	}
}