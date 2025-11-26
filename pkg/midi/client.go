package midi

import "log/slog"

// DeviceInfo описывает одно MIDI-устройство.
type DeviceInfo struct {
	ID   string
	Name string
	In   bool
	Out  bool
}

// Client представляет подключение к MIDI‑выходу.
type Client struct {
	deviceID string
}

// Open создаёт клиента для указанного устройства.
// Пока это заглушка — реальная реализация будет использовать конкретную MIDI‑библиотеку.
func Open(deviceID string) (*Client, error) {
	slog.Info("midi open (stub)", "device_id", deviceID)
	return &Client{deviceID: deviceID}, nil
}

// Close закрывает клиент.
func (c *Client) Close() error {
	slog.Info("midi close (stub)", "device_id", c.deviceID)
	return nil
}

// SendCC отправляет Control Change (stub).
func (c *Client) SendCC(channel, cc, value uint8) error {
	slog.Info("midi cc (stub)",
		"device_id", c.deviceID,
		"channel", channel,
		"cc", cc,
		"value", value,
	)
	return nil
}

// SendPC отправляет Program Change (stub).
func (c *Client) SendPC(channel, program uint8) error {
	slog.Info("midi pc (stub)",
		"device_id", c.deviceID,
		"channel", channel,
		"program", program,
	)
	return nil
}
