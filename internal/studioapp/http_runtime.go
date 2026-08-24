package studioapp

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"

	"autosyncstudio/internal/appmeta"
	"autosyncstudio/internal/bundles"
	windowsbundle "autosyncstudio/third_party/windows"
)

//go:embed index.html main.js main.backend.js main.boot.js
var staticFiles embed.FS

func (a *App) Run() error {
	ln, err := net.Listen("tcp", a.addr)
	if err != nil {
		return err
	}
	a.addr = ln.Addr().String()
	return a.RunListener(ln)
}

func (a *App) RunListener(ln net.Listener) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/main.js", a.handleMainJS)
	mux.HandleFunc("/main.backend.js", a.handleMainBackendJS)
	mux.HandleFunc("/main.boot.js", a.handleMainBootJS)
	mux.HandleFunc("/api/system", a.handleSystem)
	mux.HandleFunc("/api/ffmpeg-over-ip-tools", a.handleFFmpegOverIPTools)
	mux.HandleFunc("/api/update-ffmpeg-over-ip-tools", a.handleUpdateFFmpegOverIPTools)
	mux.HandleFunc("/api/backend-status", a.handleBackendStatus)
	mux.HandleFunc("/api/pick-file", a.handlePickFile)
	mux.HandleFunc("/api/pick-directory", a.handlePickDirectory)
	mux.HandleFunc("/api/pick-save", a.handlePickSave)
	mux.HandleFunc("/api/list-folder-videos", a.handleListFolderVideos)
	mux.HandleFunc("/api/path-exists", a.handlePathExists)
	mux.HandleFunc("/api/settings", a.handleSettings)
	mux.HandleFunc("/api/test-pyannote", a.handleTestPyannote)
	mux.HandleFunc("/api/prepare-mic-mix", a.handlePrepareMicMix)
	mux.HandleFunc("/api/cancel", a.handleCancel)
	mux.HandleFunc("/api/analyze-multicam", a.handleAnalyzeMulticam)
	mux.HandleFunc("/api/export-multicam-plan", a.handleExportMulticamPlan)
	mux.HandleFunc("/api/render-multicam", a.handleRenderMulticam)
	mux.HandleFunc("/api/render-multicam-stream", a.handleRenderMulticamStream)

	log.Printf("AutoSync Studio Multicam is ready at http://%s\n", a.addr)
	return http.Serve(ln, mux)
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a.serveEmbeddedFile(w, "index.html", "text/html; charset=utf-8")
}

func (a *App) handleMainJS(w http.ResponseWriter, r *http.Request) {
	a.serveEmbeddedFile(w, "main.js", "application/javascript; charset=utf-8")
}

func (a *App) handleMainBackendJS(w http.ResponseWriter, r *http.Request) {
	a.serveEmbeddedFile(w, "main.backend.js", "application/javascript; charset=utf-8")
}

func (a *App) handleMainBootJS(w http.ResponseWriter, r *http.Request) {
	a.serveEmbeddedFile(w, "main.boot.js", "application/javascript; charset=utf-8")
}

func (a *App) serveEmbeddedFile(w http.ResponseWriter, name, contentType string) {
	data, err := fs.ReadFile(staticFiles, name)
	if err != nil {
		http.Error(w, "embedded asset missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(data)
}

func (a *App) handleSystem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	a.writeJSON(w, http.StatusOK, systemInfoResponse{
		Name:              appmeta.Name,
		Version:           appmeta.Version,
		Address:           a.addr,
		FFmpegPath:        a.ffmpegPath,
		FFprobePath:       a.ffprobePath,
		BundledPlatform:   "windows-amd64",
		BundledComponents: bundles.ComponentsForPlatform("windows-amd64"),
		RemoteTools:       windowsbundle.GetFFmpegOverIPStatus(context.Background(), false),
	})
}
