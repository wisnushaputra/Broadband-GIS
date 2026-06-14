package utils

import (
	"log/slog"
	"os"
)

// InitLogger configures the default slog logger to output JSON.
// According to CODING_STANDARDS.md: "Every error must be logged. Log Format: JSON"
func InitLogger(env string) {
	var handler slog.Handler

	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
}
