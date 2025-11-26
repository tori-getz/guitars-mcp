package midi

import "log/slog"

// ListDevices возвращает список доступных MIDI‑устройств.
// Сейчас это заглушка — здесь позже появится реальный список из выбранной MIDI‑библиотеки.
func ListDevices() ([]DeviceInfo, error) {
	slog.Info("midi list devices (stub)")
	return []DeviceInfo{}, nil
}


