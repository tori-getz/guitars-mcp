package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"guitars-mcp/configs"
	"guitars-mcp/internal/httpapi"
	"guitars-mcp/internal/mcp"
	appnlp "guitars-mcp/internal/nlp"
	"guitars-mcp/internal/presets"
	"guitars-mcp/internal/processors"
	"guitars-mcp/internal/processors/mooer"
	"guitars-mcp/pkg/db"
	"guitars-mcp/pkg/logging"
	"guitars-mcp/pkg/midi"
	nlppkg "guitars-mcp/pkg/nlp"
)

func main() {
	// Базовая конфигурация, чтобы хотя бы что-то логировалось до загрузки .env.
	logging.Configure(false, "guitars-mcp")

	cfg := configs.LoadConfig()

	// Переконфигурируем логгер с учётом режима из конфига.
	logging.Configure(cfg.Logging.Mode == "production", "guitars-mcp")

	slog.Info("starting service",
		"http_addr", cfg.App.HTTPAddr,
		"mcp_addr", cfg.App.MCPAddr,
		"db", cfg.Database.SQLitePath,
	)

	// Подключение к SQLite через GORM.
	database, err := db.NewDB(cfg.Database.SQLitePath)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	// Presets repository/service + миграции.
	presetRepo := presets.NewRepository(database)
	presetService := presets.NewService(presetRepo)
	if err := presetService.AutoMigrate(); err != nil {
		slog.Error("failed to auto-migrate presets", "error", err)
		os.Exit(1)
	}

	// Инициализация менеджера процессоров и MIDI‑подсистемы (пока заглушка).
	procManager := processors.NewManager()
	midiClient, err := midi.Open(cfg.Midi.DefaultDeviceID)
	if err == nil && midiClient != nil {
		ge200 := mooer.NewGe200Processor("mooer-ge200:0", midiClient)
		procManager.Register(ge200)
	}

	// NLP‑слой (пока StubClient).
	nlpClient := nlppkg.NewStubClient()
	nlpService := appnlp.NewService(nlpClient)

	// HTTP сервер.
	router := httpapi.NewRouter(httpapi.Deps{
		ProcessorManager: procManager,
		PresetService:    presetService,
	})
	httpServer := &http.Server{
		Addr:    cfg.App.HTTPAddr,
		Handler: router,
	}

	// MCP‑сервер (заглушка).
	mcpServer := mcp.NewServer(mcp.Deps{
		ProcessorManager: procManager,
		PresetService:    presetService,
		NLPService:       nlpService,
	})

	go func() {
		slog.Info("http server listening", "addr", cfg.App.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
		}
	}()

	go func() {
		ctx := context.Background()
		_ = mcpServer.Start(ctx)
	}()

	// Graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}
}
