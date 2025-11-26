package presets

import "time"

// Preset — высокоуровневый пресет (метаданные).
type Preset struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	DeletedAt  *time.Time       `gorm:"index" json:"-"`
	Name       string           `json:"name"`
	Artist     string           `json:"artist"`
	Song       string           `json:"song"`
	DeviceType string           `json:"device_type"` // например, "mooer_ge200"
	Revisions  []PresetRevision `json:"revisions,omitempty"`
	Tags       []Tag            `gorm:"many2many:preset_tags;" json:"tags,omitempty"`
}

// PresetRevision — конкретная версия состояния пресета.
type PresetRevision struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	PresetID  uint      `gorm:"index" json:"preset_id"`
	Revision  int       `json:"revision"`
	Source    string    `json:"source"` // "nlp" | "manual" | "tweak"
	StateJSON string    `json:"state_json"`
}

// Tag — тег/ярлык для поиска.
type Tag struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex" json:"name"`
}
