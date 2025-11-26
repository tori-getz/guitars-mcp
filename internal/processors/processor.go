package processors

// Processor описывает абстрактный гитарный процессор.
type Processor interface {
	ID() string
	Name() string
	Capabilities() ProcessorCapabilities
	CurrentPreset() (PresetState, error)
	ApplyPreset(state PresetState) error
	ApplyParamChange(change ParamChange) error
	Close() error
}

// ProcessorCapabilities описывает доступные блоки/параметры процессора.
type ProcessorCapabilities struct {
	DeviceType string
	Blocks     []string
}

// AmpState описывает параметры усилителя.
type AmpState struct {
	Model    string  `json:"model,omitempty"`
	Gain     float64 `json:"gain,omitempty"`     // 0..1
	Bass     float64 `json:"bass,omitempty"`     // 0..1
	Mid      float64 `json:"mid,omitempty"`      // 0..1
	Treble   float64 `json:"treble,omitempty"`   // 0..1
	Presence float64 `json:"presence,omitempty"` // 0..1
	Level    float64 `json:"level,omitempty"`    // 0..1
}

// EQState — общий эквалайзер.
type EQState struct {
	Low  float64 `json:"low,omitempty"`  // 0..1
	Mid  float64 `json:"mid,omitempty"`  // 0..1
	High float64 `json:"high,omitempty"` // 0..1
}

// EffectState — простая модель эффекта с mix/time/feedback.
type EffectState struct {
	Enabled  bool    `json:"enabled,omitempty"`
	Mix      float64 `json:"mix,omitempty"`      // 0..1
	Time     float64 `json:"time,omitempty"`     // 0..1
	Feedback float64 `json:"feedback,omitempty"` // 0..1
}

// PresetState — нормализованное представление пресета.
type PresetState struct {
	Name   string      `json:"name,omitempty"`
	Amp    AmpState    `json:"amp,omitempty"`
	EQ     EQState     `json:"eq,omitempty"`
	Reverb EffectState `json:"reverb,omitempty"`
	Delay  EffectState `json:"delay,omitempty"`
}

// ParamChange описывает изменение одного параметра.
type ParamChange struct {
	Block string
	Param string
	Delta float64
}
