package middleware

import (
	"net/http"
	"strings"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func jsonError(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{
		"code":    code,
		"status":  "error",
		"message": message,
		"data":    nil,
	})
}

// AuthMiddleware: verifikasi JWT
func AuthMiddleware(jwtManager *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			jsonError(c, http.StatusUnauthorized, "missing authorization header")
			return
		}

		// Format: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			jsonError(c, http.StatusUnauthorized, "invalid authorization format")
			return
		}

		tokenString := parts[1]
		claims, err := jwtManager.VerifyToken(tokenString)
		if err != nil {
			jsonError(c, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		// Inject user info ke Gin Context
		c.Set("user_id", claims["user_id"])
		c.Set("email", claims["email"])

		c.Next()
	}
}