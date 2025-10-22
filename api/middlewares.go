package api

import (
	"net/http"

	"github.com/akshayrawat/Farmer_App/auth"
	"github.com/akshayrawat/Farmer_App/pkg/config"
	"github.com/gin-gonic/gin"
)

// RequireAuth middleware attaches auth.JWTMiddleware
func RequireAuth(cfg *config.Config) gin.HandlerFunc {
	return auth.JWTMiddleware(cfg)
}

// RequireRole ensures claims.Role == role
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claimsAny, ok := c.Get("claims")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing claims"})
			return
		}
		claims, ok := claimsAny.(*auth.Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
			return
		}
		if claims.Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}
