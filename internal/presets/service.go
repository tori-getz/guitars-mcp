package presets

import (
	"encoding/json"

	"guitars-mcp/internal/processors"
)

// Service инкапсулирует бизнес-логику поверх репозитория.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) AutoMigrate() error {
	return s.repo.AutoMigrate()
}

func (s *Service) ListPresets() ([]Preset, error) {
	return s.repo.ListPresets()
}

type CreatePresetInput struct {
	Name       string                   `json:"name"`
	Artist     string                   `json:"artist"`
	Song       string                   `json:"song"`
	DeviceType string                   `json:"device_type"`
	State      *processors.PresetState  `json:"state,omitempty"`
	Source     string                   `json:"source"`
}

func (s *Service) CreatePreset(input CreatePresetInput) (*Preset, error) {
	preset := &Preset{
		Name:       input.Name,
		Artist:     input.Artist,
		Song:       input.Song,
		DeviceType: input.DeviceType,
	}
	if err := s.repo.CreatePreset(preset); err != nil {
		return nil, err
	}

	if input.State != nil {
		stateJSON, err := json.Marshal(input.State)
		if err != nil {
			return nil, err
		}
		rev := &PresetRevision{
			PresetID:  preset.ID,
			Revision:  1,
			Source:    input.Source,
			StateJSON: string(stateJSON),
		}
		if err := s.repo.db.Create(rev).Error; err != nil {
			return nil, err
		}
	}

	return preset, nil
}

// GetLatestState возвращает последнее сохранённое состояние пресета.
func (s *Service) GetLatestState(presetID uint) (*processors.PresetState, error) {
	rev, err := s.repo.GetLatestRevision(presetID)
	if err != nil {
		return nil, err
	}
	var state processors.PresetState
	if err := json.Unmarshal([]byte(rev.StateJSON), &state); err != nil {
		return nil, err
	}
	return &state, nil
}
