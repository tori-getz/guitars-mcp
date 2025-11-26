package logging

import (
	"log/slog"
	"os"

	"github.com/MatusOllah/slogcolor"
)

// Configure настраивает глобальный логгер slog.
func Configure(isProduction bool, serviceName string) {
	var handler slog.Handler

	if isProduction {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slogcolor.NewHandler(os.Stderr, slogcolor.DefaultOptions)
	}

	logger := slog.New(handler).With("service", serviceName)
	slog.SetDefault(logger)
}


