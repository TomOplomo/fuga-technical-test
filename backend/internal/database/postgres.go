package database

import (
	"context"
	"fmt"
	stdlog "log"
	"net"
	"net/url"
	"os"
	"time"

	"fuga-backend/internal/config"
	"fuga-backend/internal/models"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	connectAttempts = 15
	connectDelay    = 2 * time.Second
)

// Connect opens the PostgreSQL connection pool. It retries for a short while
// because, with Docker Compose, the database may still be starting.
func Connect(ctx context.Context, cfg config.DBConfig, production bool) (*gorm.DB, error) {
	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, cfg.Port),
		Path:     "/" + cfg.Name,
		RawQuery: url.Values{"sslmode": {cfg.SSLMode}}.Encode(),
	}).String()

	// SQL statements are never logged in production: they may contain personal data.
	logLevel := gormlogger.Warn
	if production {
		logLevel = gormlogger.Silent
	}

	gormCfg := &gorm.Config{
		// Turns PostgreSQL unique violations into gorm.ErrDuplicatedKey.
		TranslateError: true,
		// Parameter values (payroll data) never appear in slow or failed query logs.
		Logger: gormlogger.New(stdlog.New(os.Stdout, "\r\n", stdlog.LstdFlags), gormlogger.Config{
			SlowThreshold:        200 * time.Millisecond,
			LogLevel:             logLevel,
			ParameterizedQueries: true,
		}),
	}

	var (
		db  *gorm.DB
		err error
	)
	for attempt := 1; attempt <= connectAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), gormCfg)
		if err == nil {
			sqlDB, sqlErr := db.DB()
			if sqlErr == nil {
				pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				sqlErr = sqlDB.PingContext(pingCtx)
				cancel()
			}
			if sqlErr == nil {
				sqlDB.SetMaxOpenConns(25)
				sqlDB.SetMaxIdleConns(5)
				sqlDB.SetConnMaxLifetime(time.Hour)
				log.Info().Str("host", cfg.Host).Str("database", cfg.Name).Msg("Connected to PostgreSQL")
				return db, nil
			}
			err = sqlErr
		}

		log.Warn().Int("attempt", attempt).Int("max", connectAttempts).Msg("Database not ready, retrying")
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(connectDelay):
		}
	}
	return nil, fmt.Errorf("could not connect to the database after %d attempts: %w", connectAttempts, err)
}

// Migrate creates or updates the tables from the models.
//
// AutoMigrate only adds tables, columns and indexes: it never drops anything.
// It is convenient for a template; for a real product, switch to versioned
// migrations (golang-migrate, goose, atlas...).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Candidate{},
	)
}

// Seed creates one demo account per role if that role has none yet, so the
// "log in as HR / as manager" buttons always work, then the demo candidates.
// Safe to run on every start.
func Seed(db *gorm.DB) error {
	demo := []models.User{
		{Name: "Camille (RH)", Role: models.RoleHR},
		{Name: "Lucas (Manager)", Role: models.RoleManager},
	}
	for i := range demo {
		if err := db.Where(models.User{Role: demo[i].Role}).FirstOrCreate(&demo[i]).Error; err != nil {
			return err
		}
	}
	if err := retireDemoCandidates(db); err != nil {
		return err
	}
	return seedDemoCandidates(db, demo[0].ID)
}
