package api

import (
	"net/http"

	"github.com/akshayrawat/Farmer_App/models"
	"github.com/akshayrawat/Farmer_App/services"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

type createOrderReq struct {
	BuyerID string  `json:"buyer_id" binding:"required,uuid"`
	Total   float64 `json:"total_amount" binding:"required"`
	// in future: items []OrderItemReq
}

func CreateOrderHandler(db *sqlx.DB) gin.HandlerFunc {
	osvc := services.NewOrderService(db)
	return func(c *gin.Context) {
		var r createOrderReq
		if err := c.ShouldBindJSON(&r); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		o := &models.Order{
			BuyerID: r.BuyerID,
			Total:   r.Total,
			Status:  "created",
		}
		created, err := osvc.CreateOrder(o)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create order"})
			return
		}
		// Optionally queue aggregation
		c.JSON(http.StatusCreated, gin.H{"order": created})
	}
}
