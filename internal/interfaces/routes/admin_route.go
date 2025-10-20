package routes

import (
	handler "technical-test/internal/interfaces/http"

	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(r *gin.RouterGroup, handler *handler.AuthHandler) {
	adminRoutes := r.Group("/user")
	{
		adminRoutes.POST("/register", handler.Register)
		adminRoutes.POST("/login", handler.Login)
	}
}