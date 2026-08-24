package studioapp

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *App) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := loadAppSettings()
		if err != nil {
			a.writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		a.writeJSON(w, http.StatusOK, settings)
	case http.MethodPost:
		var req appSettings
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			a.writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		req.AssemblyAIKey = strings.TrimSpace(req.AssemblyAIKey)
		req.PyannotePythonPath = strings.TrimSpace(req.PyannotePythonPath)
		req.PyannoteHFToken = strings.TrimSpace(req.PyannoteHFToken)
		req.PyannoteDevice = strings.TrimSpace(req.PyannoteDevice)
		if err := saveAppSettings(req); err != nil {
			a.writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		a.writeJSON(w, http.StatusOK, req)
	default:
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func appSettingsPath() string {
	return filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime", "settings.json")
}

func loadAppSettings() (appSettings, error) {
	path := appSettingsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return appSettings{}, nil
		}
		return appSettings{}, err
	}
	var settings appSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return appSettings{}, err
	}
	settings.AssemblyAIKey, err = decryptStoredSecret(settings.AssemblyAIKey)
	if err != nil {
		return appSettings{}, err
	}
	settings.PyannoteHFToken, err = decryptStoredSecret(settings.PyannoteHFToken)
	if err != nil {
		return appSettings{}, err
	}
	return settings, nil
}

func saveAppSettings(settings appSettings) error {
	path := appSettingsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	storedSettings := settings
	var err error
	storedSettings.AssemblyAIKey, err = encryptStoredSecret(settings.AssemblyAIKey)
	if err != nil {
		return err
	}
	storedSettings.PyannoteHFToken, err = encryptStoredSecret(settings.PyannoteHFToken)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(storedSettings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
