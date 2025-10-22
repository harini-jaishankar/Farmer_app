package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/akshayrawat/Farmer_App/api"
	"github.com/akshayrawat/Farmer_App/db"
	"github.com/akshayrawat/Farmer_App/metrics"
	"github.com/akshayrawat/Farmer_App/pkg/config"
	"github.com/akshayrawat/Farmer_App/pkg/logger"
)

func main() {
	// 1️⃣ Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	// 2️⃣ Initialize logger
	logg := logger.New(cfg.AppEnv) // <- use cfg.AppEnv, not cfg.Env
	logg.Info("🚀 Starting Farmer Platform Backend")

	// 3️⃣ Connect to database
	sqlxDB, err := db.Connect(cfg) // <- pass cfg to Connect
	if err != nil {
		logg.Fatal("❌ Database connection failed", err)
	}
	defer sqlxDB.Close()

	// 4️⃣ Run migrations (optional)
	db.Migrate()

	// 5️⃣ Initialize Gin router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// 6️⃣ Register metrics
	metrics.Register(router)

	// 7️⃣ Register routes
	api.RegisterRoutes(router, sqlxDB, cfg, logg)

	// 8️⃣ Configure server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// 9️⃣ Start server
	logg.Info(fmt.Sprintf("✅ Listening on port %d...", cfg.Port))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("❌ Server failed: %v", err)
	}
}
