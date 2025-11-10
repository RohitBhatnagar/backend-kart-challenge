package main

import (
	"github.com/backend-kart-challenge/internal/app"
	"github.com/backend-kart-challenge/pkg/config"
	"github.com/backend-kart-challenge/pkg/db"
	"github.com/backend-kart-challenge/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.New()
	defer log.Sync()

	database := db.Connect(cfg)
	database.AutoMigrate()

	server := app.SetupServer(cfg, database, log)
	log.Info("Server starting", zap.String("addr", cfg.ServerAddr))
	server.Run(cfg.ServerAddr)
}
