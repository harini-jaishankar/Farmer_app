package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/akshayrawat/Farmer_App/auth"
	"github.com/akshayrawat/Farmer_App/pkg/config"
	"github.com/akshayrawat/Farmer_App/pkg/logger"
	"github.com/akshayrawat/Farmer_App/services"
)

type registerRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
    Role     string `json:"role" binding:"required,oneof=farmer buyer admin"`
}

type loginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

func RegisterHandler(db *sqlx.DB, cfg *config.Config, logg *logger.Logger) gin.HandlerFunc {
    us := services.NewUserService(db)
    return func(c *gin.Context) {
        var req registerRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        user, err := us.CreateUser(req.Email, req.Password, req.Role)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusCreated, gin.H{"user": gin.H{"id": user.ID, "email": user.Email, "role": user.Role}})
    }
}

func LoginHandler(db *sqlx.DB, cfg *config.Config, logg *logger.Logger) gin.HandlerFunc {
    us := services.NewUserService(db)
    return func(c *gin.Context) {
        var req loginRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }
        user, err := us.Authenticate(req.Email, req.Password)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }
        // Generate token — uses cfg.JWTSecret and cfg.JWTExpiry (configured below)
        token, err := auth.GenerateToken(cfg.JWTSecret, cfg.JWTExpiry, user.ID, user.Email, user.Role)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "bearer"})
    }
}