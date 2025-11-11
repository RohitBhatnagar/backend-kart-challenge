package main

import (
	"github.com/backend-kart-challenge/internal/app"
	"github.com/backend-kart-challenge/internal/coupon"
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

	cv, err := coupon.NewBloomCouponValidator([]string{
		"/usr/src/app/data/couponbase1.gz",
		"/usr/src/app/data/couponbase2.gz",
		"/usr/src/app/data/couponbase3.gz",
	})
	if err != nil {
		log.Fatal("Failed to initialize and load coupon validator", zap.Error(err))
	}

	server := app.SetupServer(cfg, database, log, cv)
	log.Info("Server starting", zap.String("addr", cfg.ServerAddr))
	server.Run(cfg.ServerAddr)
}
