package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Setup configures the global zerolog logger.
//
//   - development: colored, human readable output;
//   - any other environment: one JSON object per line (what log collectors expect).
//
// level is a zerolog level name ("debug", "info", "warn", "error"). An empty or
// unknown value falls back to "info".
func Setup(env string, level string) {
	zerologLevel, err := zerolog.ParseLevel(level)
	if err != nil || level == "" {
		zerologLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(zerologLevel)

	if env == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		})
		return
	}

	zerolog.TimeFieldFormat = time.RFC3339
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
}
