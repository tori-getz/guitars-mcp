package processors

import "fmt"

// Info содержит публичную информацию о процессоре.
type Info struct {
	ID         string
	Name       string
	DeviceType string
}

// Manager управляет набором процессоров и активным процессором.
type Manager struct {
	processors map[string]Processor
	activeID   string
}

func NewManager() *Manager {
	return &Manager{
		processors: make(map[string]Processor),
	}
}

func (m *Manager) Register(p Processor) {
	if p == nil {
		return
	}
	m.processors[p.ID()] = p
	if m.activeID == "" {
		m.activeID = p.ID()
	}
}

func (m *Manager) SetActive(id string) error {
	if _, ok := m.processors[id]; !ok {
		return fmt.Errorf("processor not found: %s", id)
	}
	m.activeID = id
	return nil
}

func (m *Manager) GetActive() (Processor, error) {
	if m.activeID == "" {
		return nil, fmt.Errorf("no active processor")
	}
	p, ok := m.processors[m.activeID]
	if !ok {
		return nil, fmt.Errorf("active processor not found: %s", m.activeID)
	}
	return p, nil
}

func (m *Manager) List() []Info {
	infos := make([]Info, 0, len(m.processors))
	for id, p := range m.processors {
		caps := p.Capabilities()
		infos = append(infos, Info{
			ID:         id,
			Name:       p.Name(),
			DeviceType: caps.DeviceType,
		})
	}
	return infos
}
