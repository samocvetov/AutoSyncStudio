package studioapp

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	windowsbundle "autosyncstudio/third_party/windows"
)

func (a *App) handleFFmpegOverIPTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	a.writeJSON(w, http.StatusOK, windowsbundle.GetFFmpegOverIPStatus(r.Context(), true))
}

func (a *App) handleUpdateFFmpegOverIPTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	status, err := windowsbundle.UpdateFFmpegOverIP(r.Context())
	if err != nil {
		a.writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, status)
}

func (a *App) handleBackendStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req backendStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	status := a.inspectBackendStatus(req)
	a.writeJSON(w, http.StatusOK, status)
}

func (a *App) handlePickFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if runtime.GOOS != "windows" {
		a.writeError(w, http.StatusNotImplemented, "native picker is only implemented for Windows builds")
		return
	}

	var req pickerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	path, err := windowsPickFile(req.Kind)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, pickerResponse{Path: path})
}

func (a *App) handlePickDirectory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if runtime.GOOS != "windows" {
		a.writeError(w, http.StatusNotImplemented, "native picker is only implemented for Windows builds")
		return
	}

	path, err := windowsPickDirectory()
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, pickerResponse{Path: path})
}

func (a *App) handleListFolderVideos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req folderVideosRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateExistingDirectory(req.FolderPath, "folderPath"); err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	paths, err := listMulticamFolderVideoPaths(req.FolderPath)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	files := make([]string, 0, len(paths))
	for _, path := range paths {
		files = append(files, filepath.Base(path))
	}
	a.writeJSON(w, http.StatusOK, folderVideosResponse{
		FolderPath: req.FolderPath,
		Paths:      paths,
		Files:      files,
	})
}

func (a *App) handlePickSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if runtime.GOOS != "windows" {
		a.writeError(w, http.StatusNotImplemented, "native picker is only implemented for Windows builds")
		return
	}

	var req pickerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	path, err := windowsPickSave(req.Kind, req.Path)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, pickerResponse{Path: path})
}

func (a *App) handlePathExists(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req pathExistsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	path := strings.TrimSpace(req.Path)
	if path == "" {
		a.writeJSON(w, http.StatusOK, pathExistsResponse{Exists: false})
		return
	}
	_, err := os.Stat(path)
	if err != nil {
		a.writeJSON(w, http.StatusOK, pathExistsResponse{Exists: false})
		return
	}
	a.writeJSON(w, http.StatusOK, pathExistsResponse{Exists: true})
}
