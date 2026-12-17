package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"fuga-backend/internal/ai"
	"fuga-backend/internal/auth"
	"fuga-backend/internal/config"
	"fuga-backend/internal/database"
	"fuga-backend/internal/logger"
	"fuga-backend/internal/repository"
	"fuga-backend/internal/server"
	"fuga-backend/internal/services"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// The logger is not configured yet: print the problems plainly.
		logger.Setup("development", "info")
		log.Fatal().Msgf("Invalid configuration:\n%v", err)
	}
	logger.Setup(cfg.AppEnv, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DB, cfg.IsProduction())
	if err != nil {
		log.Fatal().Err(err).Msg("Database connection failed")
	}
	if err := database.Migrate(db); err != nil {
		log.Fatal().Err(err).Msg("Database migration failed")
	}
	if err := database.Seed(db); err != nil {
		log.Fatal().Err(err).Msg("Database seed failed")
	}

	userRepo := repository.NewUserRepository(db)
	candidateRepo := repository.NewCandidateRepository(db)
	tokens := auth.NewTokenManager(cfg.JWT)

	router, err := server.NewRouter(server.Dependencies{
		Config:    cfg,
		DB:        db,
		Tokens:    tokens,
		Users:     userRepo,
		Auth:      services.NewAuthService(userRepo, tokens, cfg.DemoPassword),
		User:      services.NewUserService(userRepo),
		Candidate: services.NewCandidateService(candidateRepo, ai.New(cfg.GeminiAPIKey, cfg.GeminiModel)),
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Router setup failed")
	}

	log.Info().Str("env", cfg.AppEnv).Msg("Starting API")
	if err := server.New(cfg.Port, router).Run(ctx); err != nil {
		log.Fatal().Err(err).Msg("HTTP server stopped with an error")
	}
	closeDB(db)
	log.Info().Msg("Bye")
}

func closeDB(db *gorm.DB) {
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
