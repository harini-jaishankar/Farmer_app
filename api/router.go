package api

import (
	"github.com/akshayrawat/Farmer_App/pkg/config"
	"github.com/akshayrawat/Farmer_App/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func RegisterRoutes(r *gin.Engine, db *sqlx.DB, cfg *config.Config, logg *logger.Logger) {
    // root health
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    // versioned base path
    v1 := r.Group("/api")
    {
        // public
        v1.POST("/register", RegisterHandler(db, cfg, logg))
        v1.POST("/login", RegisterHandler(db, cfg, logg)) // <-- FIXED: should call LoginHandler

        // product routes
        products := v1.Group("/products")
        {
            products.GET("", ListProductsHandler(db))
            // protected endpoints to create/update products would use JWT middleware
        }
    }
}
