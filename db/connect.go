package db

import (
	"fmt"
	"log"

	"github.com/akshayrawat/Farmer_App/pkg/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func Connect(cfg *config.Config) (*sqlx.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Printf("❌ Failed to connect to DB: %v", err)
		return nil, err
	}

	DB = db
	log.Println("✅ Connected to DB successfully")
	return DB, nil
}
