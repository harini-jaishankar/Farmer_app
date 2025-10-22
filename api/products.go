package api

import (
	"net/http"

	"github.com/akshayrawat/Farmer_App/models"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func ListProductsHandler(db *sqlx.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var products []models.Product
        err := db.Select(&products, "SELECT id, farmer_id, name, quantity, unit, quality_grade, price_per_unit, created_at, updated_at FROM products LIMIT 100")
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch products"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"products": products})
    }
}

