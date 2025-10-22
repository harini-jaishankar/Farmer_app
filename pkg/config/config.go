package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
    AppEnv     string
    Env        string
    Port       int
    JWTSecret  string
    JWTExpiry  int // token expiry (units decided by auth.GenerateToken usage)
    DatabaseURL string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    DBSSLMode  string

    S3Bucket string
    S3Region string
}

func Load() (*Config, error) {
    if err := godotenv.Load("config/app.env"); err != nil {
        log.Println("⚠️  No .env file found, using environment variables")
    }

    port := 8080
    if s := os.Getenv("APP_PORT"); s != "" {
        if v, err := strconv.Atoi(s); err == nil {
            port = v
        }
    }

    jwtExpiry := 24 // default (units: hours or whatever auth.GenerateToken expects)
    if s := os.Getenv("JWT_EXPIRY"); s != "" {
        if v, err := strconv.Atoi(s); err == nil {
            jwtExpiry = v
        }
    }

    dbPort := os.Getenv("DB_PORT")
    if dbPort == "" {
        dbPort = "5432"
    }

    cfg := &Config{
        AppEnv:    os.Getenv("APP_ENV"),
        Env:       os.Getenv("APP_ENV"),
        Port:      port,
        JWTSecret: os.Getenv("JWT_SECRET"),
        JWTExpiry: jwtExpiry,

        DBHost:     os.Getenv("DB_HOST"),
        DBPort:     dbPort,
        DBUser:     os.Getenv("DB_USER"),
        DBPassword: os.Getenv("DB_PASSWORD"),
        DBName:     os.Getenv("DB_NAME"),
        DBSSLMode:  os.Getenv("DB_SSLMODE"),

        S3Bucket: os.Getenv("S3_BUCKET"),
        S3Region: os.Getenv("S3_REGION"),
    }

    // build DatabaseURL (postgres) for callers that expect a single DSN
    if cfg.DBHost != "" && cfg.DBUser != "" && cfg.DBName != "" {
        cfg.DatabaseURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
            cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)
    }

    // Simple validation
    if cfg.DatabaseURL == "" {
        return nil, fmt.Errorf("database config incomplete")
	}
	return cfg, nil
}
