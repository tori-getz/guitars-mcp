package nlp

// TargetToneDescription — высокоуровневое описание желаемого тона.
type TargetToneDescription struct {
	Artist       string   `json:"artist,omitempty"`
	Song         string   `json:"song,omitempty"`
	Genre        string   `json:"genre,omitempty"`
	Aggression   float64  `json:"aggression,omitempty"` // 0..1
	LowBoost     float64  `json:"low_boost,omitempty"`  // -1..1
	HighBoost    float64  `json:"high_boost,omitempty"` // -1..1
	Effects      []string `json:"effects,omitempty"`    // reverb, delay, chorus...
	Notes        string   `json:"notes,omitempty"`
}

// PresetContext описывает текущий контекст (устройство и пресет).
type PresetContext struct {
	DeviceType string `json:"device_type,omitempty"`
}


