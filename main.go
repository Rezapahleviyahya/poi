package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/poi/internal/config"
	"github.com/user/poi/internal/database"
	"github.com/user/poi/internal/handler"
	"github.com/user/poi/internal/repository"
	"github.com/user/poi/internal/router"
	"github.com/user/poi/internal/service"
)

func main() {
	// 1. Load Application Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 2. Connect to PostGIS Database
	log.Printf("Connecting to PostGIS at %s:%s/%s...", cfg.DBHost, cfg.DBPort, cfg.DBName)
	pool, err := database.NewPostgresPool(ctx, cfg.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to PostGIS: %v", err)
	}
	defer pool.Close()

	// 3. Auto Migrate Schema
	migrationPath := "db/migrations/000001_init_schema.up.sql"
	if err := database.AutoMigrate(context.Background(), pool, migrationPath); err != nil {
		log.Printf("Migration notice: %v", err)
	}

	// 4. Initialize Repository, Service, and Handler layers
	poiRepo := repository.NewPOIRepository(pool)
	poiService := service.NewPOIService(poiRepo)
	poiHandler := handler.NewPOIHandler(poiService)

	// 5. Setup Gin Router
	r := router.SetupRouter(pool, poiHandler)

	// 6. Graceful HTTP Server Launch
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		log.Printf("Starting POI Backend Service on port %s...", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server startup failed: %v", err)
		}
	}()

	// Listen for interrupt signals to shut down gracefully
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down POI Backend Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting cleanly.")
}
