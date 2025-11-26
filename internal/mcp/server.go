package mcp

import (
	"context"
	"log/slog"

	"guitars-mcp/internal/nlp"
	"guitars-mcp/internal/presets"
	"guitars-mcp/internal/processors"
)

// Deps описывает зависимости MCP‑сервера.
type Deps struct {
	ProcessorManager *processors.Manager
	PresetService    *presets.Service
	NLPService       *nlp.Service
}

// Server — каркас MCP‑сервера.
// Реальная интеграция с протоколом MCP может быть добавлена позднее;
// сейчас это просто слой с методами для инструментов.
type Server struct {
	deps Deps
}

func NewServer(deps Deps) *Server {
	return &Server{deps: deps}
}

// Start запускает MCP‑сервер (заглушка).
func (s *Server) Start(ctx context.Context) error {
	slog.Info("MCP server stub started")
	<-ctx.Done()
	slog.Info("MCP server stub stopped")
	return nil
}

// ListProcessors реализует инструмент list_processors.
func (s *Server) ListProcessors() []processors.Info {
	return s.deps.ProcessorManager.List()
}

// SelectProcessor реализует инструмент select_processor.
func (s *Server) SelectProcessor(id string) error {
	return s.deps.ProcessorManager.SetActive(id)
}

// ListPresets реализует инструмент list_presets.
func (s *Server) ListPresets() ([]presets.Preset, error) {
	return s.deps.PresetService.ListPresets()
}

// Остальные инструменты (load/store/generate/tweak_*) пока оставляем как заготовки.


