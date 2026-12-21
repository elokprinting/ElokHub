package main

import (
	"log"
	"os"

	"elokhub/backend/internal/app"
	"elokhub/backend/internal/config"
	"elokhub/backend/internal/database"
	"elokhub/backend/internal/realtime"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(cfg.UploadDir, 0755); err != nil {
		log.Fatalf("failed to create upload directory: %v", err)
	}
	if err := os.MkdirAll(cfg.MaterialsDir, 0755); err != nil {
		log.Fatalf("failed to create materials directory: %v", err)
	}
	if err := os.MkdirAll(cfg.PPTDir, 0755); err != nil {
		log.Fatalf("failed to create ppt directory: %v", err)
	}
	if cfg.Venue3DDir != "" {
		if err := os.MkdirAll(cfg.Venue3DDir, 0755); err != nil {
			log.Fatalf("failed to create venue3d directory: %v", err)
		}
	}
	if cfg.AudioDir != "" {
		if err := os.MkdirAll(cfg.AudioDir, 0755); err != nil {
			log.Fatalf("failed to create audio directory: %v", err)
		}
	}

	db, err := database.ConnectAndMigrate(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer db.Close()

	if err := database.SeedInitialData(db); err != nil {
		log.Fatalf("database seed failed: %v", err)
	}

	if os.Getenv("JWT_SECRET") == "" {
		if persistedSecret, err := database.EnsureJWTSecret(db, cfg.JWTSecret); err == nil {
			cfg.JWTSecret = persistedSecret
		}
	}

	hub := realtime.NewHub()
	fiberApp := app.NewFiberApp(db, cfg, hub)

	log.Printf("ElokHub server listening on http://localhost:%s", cfg.Port)
	if err := fiberApp.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
