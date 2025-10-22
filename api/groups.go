package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/akshayrawat/Farmer_App/models"
)

type createGroupReq struct {
    Name         string  `json:"name" binding:"required"`
    Description  *string `json:"description"`
    CreatedBy    *string `json:"created_by" binding:"omitempty,uuid"`
    MinQtyThresh *int64  `json:"min_qty_threshold"`
}

func CreateGroupHandler(db *sqlx.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var r createGroupReq
        if err := c.ShouldBindJSON(&r); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        q := `INSERT INTO groups (name, description, created_by, min_qty_threshold) 
VALUES ($1,$2,$3,COALESCE(NULLIF($4,0),0)) RETURNING id, name, description, created_by, min_qty_threshold, created_at`
        var g models.Group
        var minQty int64
        if r.MinQtyThresh != nil {
            minQty = *r.MinQtyThresh
        }
        err := db.Get(&g, q, r.Name, r.Description, r.CreatedBy, minQty)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create group"})
            return
        }
        c.JSON(http.StatusCreated, gin.H{"group": g})
    }
}

func ListGroupsHandler(db *sqlx.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        var groups []models.Group
        if err := db.Select(&groups, "SELECT id, name, description, created_by, min_qty_threshold, created_at FROM groups LIMIT 100"); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load groups"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"groups": groups})
    }
}
