package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type paymentInitReq struct {
	OrderID string  `json:"order_id" binding:"required,uuid"`
	Amount  float64 `json:"amount" binding:"required"`
	Method  string  `json:"method" binding:"required"`
}

func InitiatePaymentHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var r paymentInitReq
		if err := c.ShouldBindJSON(&r); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// In production: call payment gateway and create Payment record
		c.JSON(http.StatusOK, gin.H{"message": "payment initiated (stub)", "order_id": r.OrderID})
	}
}

func PaymentWebhookHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// process gateway webhook (idempotent)
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
