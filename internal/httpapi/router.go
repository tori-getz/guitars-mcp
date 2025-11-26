package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"guitars-mcp/internal/presets"
	"guitars-mcp/internal/processors"
	"guitars-mcp/pkg/midi"
)

type Deps struct {
	ProcessorManager *processors.Manager
	PresetService    *presets.Service
}

// NewRouter создаёт HTTP‑маршрутизатор.
func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()

	// healthcheck
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// MIDI devices list
	mux.HandleFunc("/midi/devices", func(w http.ResponseWriter, r *http.Request) {
		devs, err := midi.ListDevices()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, devs)
	})

	// processors list
	mux.HandleFunc("/processors", func(w http.ResponseWriter, r *http.Request) {
		infos := deps.ProcessorManager.List()
		writeJSON(w, infos)
	})

	// select processor
	mux.HandleFunc("/processors/select", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			ProcessorID string `json:"processor_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if err := deps.ProcessorManager.SetActive(body.ProcessorID); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	// presets list
	mux.HandleFunc("/presets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ps, err := deps.PresetService.ListPresets()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, ps)
		case http.MethodPost:
			var body presets.CreatePresetInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, "invalid body", http.StatusBadRequest)
				return
			}
			p, err := deps.PresetService.CreatePreset(body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			writeJSON(w, p)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	// apply preset: POST /presets/{id}/apply
	mux.HandleFunc("/presets/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		// ожидаем путь вида /presets/{id}/apply
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 3 || parts[0] != "presets" || parts[2] != "apply" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		id64, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			http.Error(w, "invalid preset id", http.StatusBadRequest)
			return
		}
		presetID := uint(id64)

		state, err := deps.PresetService.GetLatestState(presetID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		proc, err := deps.ProcessorManager.GetActive()
		if err != nil {
			http.Error(w, "no active processor: "+err.Error(), http.StatusBadRequest)
			return
		}

		if err := proc.ApplyPreset(*state); err != nil {
			slog.Error("failed to apply preset", "preset_id", presetID, "error", err)
			http.Error(w, "failed to apply preset", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}


