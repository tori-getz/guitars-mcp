package nlp

import (
	"guitars-mcp/internal/processors"
	nlppkg "guitars-mcp/pkg/nlp"
)

// Service инкапсулирует работу с LLM‑клиентом и маппинг в доменные структуры.
type Service struct {
	client nlppkg.Client
}

func NewService(client nlppkg.Client) *Service {
	return &Service{client: client}
}

// InterpretPrompt превращает фразу пользователя в высокоуровневое описание тона.
func (s *Service) InterpretPrompt(prompt string, deviceType string) (nlppkg.TargetToneDescription, error) {
	ctx := nlppkg.PresetContext{DeviceType: deviceType}
	return s.client.GenerateTargetTone(prompt, ctx)
}

// GeneratePresetState — заглушка, которая в будущем будет строить PresetState по описанию тона.
func (s *Service) GeneratePresetState(target nlppkg.TargetToneDescription, caps processors.ProcessorCapabilities) (processors.PresetState, error) {
	// TODO: добавить правила/LLM‑подсказки для маппинга target → PresetState.
	return processors.PresetState{}, nil
}

// TweakFromPrompt — заглушка, которая будет превращать короткие подсказки
// ("чуть жёстче", "больше низа") в список ParamChange.
func (s *Service) TweakFromPrompt(prompt string, caps processors.ProcessorCapabilities) ([]processors.ParamChange, error) {
	// TODO: реализовать маппинг текста в набор изменений параметров.
	return nil, nil
}
