package presets

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&Preset{}, &PresetRevision{}, &Tag{})
}

func (r *Repository) CreatePreset(p *Preset) error {
	return r.db.Create(p).Error
}

func (r *Repository) ListPresets() ([]Preset, error) {
	var presets []Preset
	err := r.db.Preload("Tags").Find(&presets).Error
	return presets, err
}

func (r *Repository) GetPreset(id uint) (*Preset, error) {
	var p Preset
	if err := r.db.Preload("Tags").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetLatestRevision(presetID uint) (*PresetRevision, error) {
	var rev PresetRevision
	if err := r.db.
		Where("preset_id = ?", presetID).
		Order("revision DESC").
		First(&rev).Error; err != nil {
		return nil, err
	}
	return &rev, nil
}
