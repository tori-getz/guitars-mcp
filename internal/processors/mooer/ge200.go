package mooer

import (
	"guitars-mcp/internal/processors"
	"guitars-mcp/pkg/midi"
)

// Ge200Processor — минимальная заглушка под Mooer GE200.
type Ge200Processor struct {
	id     string
	client *midi.Client
}

func NewGe200Processor(id string, client *midi.Client) *Ge200Processor {
	return &Ge200Processor{id: id, client: client}
}

func (p *Ge200Processor) ID() string { return p.id }

func (p *Ge200Processor) Name() string { return "Mooer GE200" }

func (p *Ge200Processor) Capabilities() processors.ProcessorCapabilities {
	return processors.ProcessorCapabilities{
		DeviceType: "mooer_ge200",
		Blocks:     []string{},
	}
}

func (p *Ge200Processor) CurrentPreset() (processors.PresetState, error) {
	// пока возвращаем пустой стейт
	return processors.PresetState{}, nil
}

func (p *Ge200Processor) ApplyPreset(state processors.PresetState) error {
	// Здесь можно добавить выбор слота пресета по Program Change,
	// если ты решишь хранить номер слота в PresetState.
	//
	// Пока просто отправляем набор CC на основе текущего состояния.

	// AMP
	_ = p.applyScalar("amp", "gain", state.Amp.Gain)
	_ = p.applyScalar("amp", "bass", state.Amp.Bass)
	_ = p.applyScalar("amp", "mid", state.Amp.Mid)
	_ = p.applyScalar("amp", "treble", state.Amp.Treble)
	_ = p.applyScalar("amp", "presence", state.Amp.Presence)
	_ = p.applyScalar("amp", "level", state.Amp.Level)

	// REVERB / DELAY
	_ = p.applyScalar("reverb", "mix", state.Reverb.Mix)
	_ = p.applyScalar("delay", "mix", state.Delay.Mix)
	_ = p.applyScalar("delay", "feedback", state.Delay.Feedback)

	return nil
}

func (p *Ge200Processor) ApplyParamChange(change processors.ParamChange) error {
	// Простой вариант: интерпретируем Delta как абсолютное значение 0..1.
	return p.applyScalar(change.Block, change.Param, change.Delta)
}

func (p *Ge200Processor) Close() error {
	return p.client.Close()
}

// applyScalar маппит нормализованное значение 0..1 на CC 0..127 и отправляет его.
func (p *Ge200Processor) applyScalar(block, param string, value float64) error {
	m := findCCMapping(block, param)
	if m == nil {
		return nil
	}
	if value < m.MinValue {
		value = m.MinValue
	}
	if value > m.MaxValue {
		value = m.MaxValue
	}
	// Нормализуем в диапазон 0..127.
	norm := (value - m.MinValue) / (m.MaxValue - m.MinValue)
	ccVal := uint8(norm * 127.0)
	return p.client.SendCC(0, m.CC, ccVal)
}


