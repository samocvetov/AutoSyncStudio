package studioapp

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"autosyncstudio/internal/bundles"
	windowsbundle "autosyncstudio/third_party/windows"
)

//go:embed fonts/*
var embeddedFontFiles embed.FS

const (
	defaultAddr           = "127.0.0.1:8421"
	defaultSampleRate     = 16000
	defaultAnalyzeSeconds = 180.0
	defaultMaxLagSeconds  = 12.0
	defaultMulticamMaxLag = 900.0
	coarseWindowSamples   = 320
	fineWindowSamples     = 80
	syncConsensusMinScore = 0.18
)

type App struct {
	addr        string
	ffmpegPath  string
	ffprobePath string
	mu          sync.Mutex
	currentCmd  *exec.Cmd
	currentTask context.CancelFunc
}

type progressEvent struct {
	Percent             float64                        `json:"percent,omitempty"`
	Message             string                         `json:"message,omitempty"`
	Done                bool                           `json:"done,omitempty"`
	Error               string                         `json:"error,omitempty"`
	OutputPath          string                         `json:"outputPath,omitempty"`
	Duration            string                         `json:"duration,omitempty"`
	TranscriptSource    string                         `json:"transcriptSource,omitempty"`
	SRTPath             string                         `json:"srtPath,omitempty"`
	TextPath            string                         `json:"textPath,omitempty"`
	ASSPath             string                         `json:"assPath,omitempty"`
	Command             string                         `json:"command,omitempty"`
	Shots               []multicamShotSummary          `json:"shots,omitempty"`
	RenderSegments      []multicamRenderSegmentSummary `json:"renderSegments,omitempty"`
	TotalTime           float64                        `json:"totalTime,omitempty"`
	PlanPath            string                         `json:"planPath,omitempty"`
	AudioTrimStart      float64                        `json:"audioTrimStart,omitempty"`
	AudioTrimEnd        float64                        `json:"audioTrimEnd,omitempty"`
	PreviewMode         string                         `json:"previewMode,omitempty"`
	PreviewWindowStart  float64                        `json:"previewWindowStart,omitempty"`
	PreviewWindowEnd    float64                        `json:"previewWindowEnd,omitempty"`
	PreviewBoundary     float64                        `json:"previewBoundary,omitempty"`
	TimingWarnings      []string                       `json:"timingWarnings,omitempty"`
	AssemblyAICachePath string                         `json:"assemblyAiCachePath,omitempty"`
	AssemblyAICacheUsed bool                           `json:"assemblyAiCacheUsed,omitempty"`
	RenderTimingMode    string                         `json:"renderTimingMode,omitempty"`
	RenderAssemblyMode  string                         `json:"renderAssemblyMode,omitempty"`
	UniqueVideoInputs   int                            `json:"uniqueVideoInputs,omitempty"`
	RenderSegmentCount  int                            `json:"renderSegmentCount,omitempty"`
}

type apiError struct {
	Error string `json:"error"`
}

type pickerRequest struct {
	Kind string `json:"kind"`
	Path string `json:"path,omitempty"`
}

type pickerResponse struct {
	Path string `json:"path"`
}

type pathExistsRequest struct {
	Path string `json:"path"`
}

type pathExistsResponse struct {
	Exists bool `json:"exists"`
}

type appSettings struct {
	AssemblyAIKey      string `json:"assemblyAiKey,omitempty"`
	PyannotePythonPath string `json:"pyannotePythonPath,omitempty"`
	PyannoteHFToken    string `json:"pyannoteHfToken,omitempty"`
	PyannoteDevice     string `json:"pyannoteDevice,omitempty"`
}

type systemInfoResponse struct {
	Name              string                           `json:"name"`
	Version           string                           `json:"version"`
	Address           string                           `json:"address"`
	FFmpegPath        string                           `json:"ffmpegPath"`
	FFprobePath       string                           `json:"ffprobePath"`
	BundledPlatform   string                           `json:"bundledPlatform"`
	BundledComponents []bundles.NamedComponent         `json:"bundledComponents"`
	RemoteTools       windowsbundle.FFmpegOverIPStatus `json:"remoteTools"`
}

type backendStatusRequest struct {
	ExecutionMode    string `json:"executionMode"`
	RemoteAddress    string `json:"remoteAddress"`
	RemoteSecret     string `json:"remoteSecret"`
	RemoteClientPath string `json:"remoteClientPath"`
}

type backendStatusResponse struct {
	Mode            string `json:"mode"`
	OverallStatus   string `json:"overallStatus"`
	ModeLabel       string `json:"modeLabel"`
	ClientStatus    string `json:"clientStatus"`
	ServerStatus    string `json:"serverStatus"`
	BackendReady    bool   `json:"backendReady"`
	ServerReachable bool   `json:"serverReachable"`
	ClientFound     bool   `json:"clientFound"`
	ResolvedClient  string `json:"resolvedClient"`
	ResolvedAddress string `json:"resolvedAddress"`
	Message         string `json:"message"`
}

type syncAnalyzeRequest struct {
	VideoPath      string  `json:"videoPath"`
	AudioPath      string  `json:"audioPath"`
	AnalyzeSeconds float64 `json:"analyzeSeconds"`
	MaxLagSeconds  float64 `json:"maxLagSeconds"`
}

type syncAnalyzeResponse struct {
	DelaySeconds   float64 `json:"delaySeconds"`
	DelayMs        int     `json:"delayMs"`
	Confidence     float64 `json:"confidence"`
	VideoDuration  float64 `json:"videoDuration"`
	AudioDuration  float64 `json:"audioDuration"`
	Recommendation string  `json:"recommendation"`
	RenderSummary  string  `json:"renderSummary"`
}

type syncRenderRequest struct {
	VideoPath        string  `json:"videoPath"`
	AudioPath        string  `json:"audioPath"`
	OutputPath       string  `json:"outputPath"`
	PreviewSeconds   float64 `json:"previewSeconds"`
	DelaySeconds     float64 `json:"delaySeconds"`
	CRF              int     `json:"crf"`
	Preset           string  `json:"preset"`
	ExecutionMode    string  `json:"executionMode"`
	RemoteAddress    string  `json:"remoteAddress"`
	RemoteSecret     string  `json:"remoteSecret"`
	RemoteClientPath string  `json:"remoteClientPath"`
}

type syncRenderResponse struct {
	OutputPath string `json:"outputPath"`
	Duration   string `json:"duration"`
	Command    string `json:"command"`
}

type multicamAnalyzeRequest struct {
	MasterAudioPath string                       `json:"masterAudioPath"`
	CameraPaths     []string                     `json:"cameraPaths"`
	CameraTracks    []multicamCameraTrackRequest `json:"cameraTracks,omitempty"`
	AnalyzeSeconds  float64                      `json:"analyzeSeconds"`
	MaxLagSeconds   float64                      `json:"maxLagSeconds"`
}

type multicamCameraTrackRequest struct {
	Slot                 int      `json:"slot"`
	FolderPath           string   `json:"folderPath,omitempty"`
	Paths                []string `json:"paths"`
	SourceType           string   `json:"sourceType,omitempty"`
	LeftSpeaker          string   `json:"leftSpeaker,omitempty"`
	RightSpeaker         string   `json:"rightSpeaker,omitempty"`
	ManualSpeakerMapping bool     `json:"manualSpeakerMapping,omitempty"`
}

type multicamCameraResult struct {
	TrackIndex           int     `json:"trackIndex,omitempty"`
	TrackSlot            int     `json:"trackSlot,omitempty"`
	PartIndex            int     `json:"partIndex,omitempty"`
	FolderPath           string  `json:"folderPath,omitempty"`
	SourceType           string  `json:"sourceType,omitempty"`
	Path                 string  `json:"path"`
	DelaySeconds         float64 `json:"delaySeconds"`
	DelayMs              int     `json:"delayMs"`
	Confidence           float64 `json:"confidence"`
	Duration             float64 `json:"duration"`
	CoverageStart        float64 `json:"coverageStart,omitempty"`
	CoverageEnd          float64 `json:"coverageEnd,omitempty"`
	Recommendation       string  `json:"recommendation"`
	SyncWarning          string  `json:"syncWarning,omitempty"`
	DetectedLeftSpeaker  string  `json:"detectedLeftSpeaker,omitempty"`
	DetectedRightSpeaker string  `json:"detectedRightSpeaker,omitempty"`
	MappingConfidence    float64 `json:"mappingConfidence,omitempty"`
}

type multicamAnalyzeResponse struct {
	MasterAudioPath string                 `json:"masterAudioPath"`
	Cameras         []multicamCameraResult `json:"cameras"`
}

type multicamExportRequest struct {
	MasterAudioPath  string                       `json:"masterAudioPath"`
	CameraPaths      []string                     `json:"cameraPaths"`
	CameraTracks     []multicamCameraTrackRequest `json:"cameraTracks,omitempty"`
	AnalyzeSeconds   float64                      `json:"analyzeSeconds"`
	MaxLagSeconds    float64                      `json:"maxLagSeconds"`
	MeasuredCameras  []multicamCameraResult       `json:"measuredCameras,omitempty"`
	OutputDir        string                       `json:"outputDir"`
	CRF              int                          `json:"crf"`
	Preset           string                       `json:"preset"`
	ExecutionMode    string                       `json:"executionMode"`
	RemoteAddress    string                       `json:"remoteAddress"`
	RemoteSecret     string                       `json:"remoteSecret"`
	RemoteClientPath string                       `json:"remoteClientPath"`
}

type multicamExportPlan struct {
	TrackIndex   int     `json:"trackIndex,omitempty"`
	TrackSlot    int     `json:"trackSlot,omitempty"`
	PartIndex    int     `json:"partIndex,omitempty"`
	SourceType   string  `json:"sourceType,omitempty"`
	Path         string  `json:"path"`
	DelaySeconds float64 `json:"delaySeconds"`
	DelayMs      int     `json:"delayMs"`
	Confidence   float64 `json:"confidence"`
	OutputPath   string  `json:"outputPath"`
	Strategy     string  `json:"strategy"`
	Command      string  `json:"command"`
}

type multicamExportResponse struct {
	MasterAudioPath string               `json:"masterAudioPath"`
	OutputDir       string               `json:"outputDir"`
	Plans           []multicamExportPlan `json:"plans"`
	Note            string               `json:"note"`
}

type multicamRenderRequest struct {
	MasterAudioPath   string                       `json:"masterAudioPath"`
	CameraPaths       []string                     `json:"cameraPaths"`
	CameraTracks      []multicamCameraTrackRequest `json:"cameraTracks,omitempty"`
	AnalyzeSeconds    float64                      `json:"analyzeSeconds"`
	MaxLagSeconds     float64                      `json:"maxLagSeconds"`
	MeasuredCameras   []multicamCameraResult       `json:"measuredCameras,omitempty"`
	OutputPath        string                       `json:"outputPath"`
	PreviewSeconds    float64                      `json:"previewSeconds"`
	PreviewMode       string                       `json:"previewMode,omitempty"`
	CRF               int                          `json:"crf"`
	Preset            string                       `json:"preset"`
	ExecutionMode     string                       `json:"executionMode"`
	RemoteAddress     string                       `json:"remoteAddress"`
	RemoteSecret      string                       `json:"remoteSecret"`
	RemoteClientPath  string                       `json:"remoteClientPath"`
	ShotWindowSeconds float64                      `json:"shotWindowSeconds"`
	MinShotSeconds    float64                      `json:"minShotSeconds"`
	PrimaryCamera     int                          `json:"primaryCamera"`
	EditMode          string                       `json:"editMode"`
	AssemblyAIKey     string                       `json:"assemblyAiKey"`
}

type multicamRenderResponse struct {
	OutputPath          string                         `json:"outputPath"`
	Duration            string                         `json:"duration"`
	Command             string                         `json:"command"`
	Shots               []multicamShotSummary          `json:"shots"`
	RenderSegments      []multicamRenderSegmentSummary `json:"renderSegments,omitempty"`
	TotalSeconds        float64                        `json:"totalSeconds"`
	PlanPath            string                         `json:"planPath,omitempty"`
	AudioTrimStart      float64                        `json:"audioTrimStart,omitempty"`
	AudioTrimEnd        float64                        `json:"audioTrimEnd,omitempty"`
	PreviewMode         string                         `json:"previewMode,omitempty"`
	PreviewWindowStart  float64                        `json:"previewWindowStart,omitempty"`
	PreviewWindowEnd    float64                        `json:"previewWindowEnd,omitempty"`
	PreviewBoundary     float64                        `json:"previewBoundary,omitempty"`
	TimingWarnings      []string                       `json:"timingWarnings,omitempty"`
	AssemblyAICachePath string                         `json:"assemblyAiCachePath,omitempty"`
	AssemblyAICacheUsed bool                           `json:"assemblyAiCacheUsed,omitempty"`
	RenderTimingMode    string                         `json:"renderTimingMode,omitempty"`
	RenderAssemblyMode  string                         `json:"renderAssemblyMode,omitempty"`
	UniqueVideoInputs   int                            `json:"uniqueVideoInputs,omitempty"`
	RenderSegmentCount  int                            `json:"renderSegmentCount,omitempty"`
}

type multicamShotSummary struct {
	CameraIndex int     `json:"cameraIndex"`
	Start       float64 `json:"start"`
	End         float64 `json:"end"`
}

type multicamRenderSegmentSummary struct {
	TrackIndex      int     `json:"trackIndex,omitempty"`
	TrackSlot       int     `json:"trackSlot,omitempty"`
	PartIndex       int     `json:"partIndex,omitempty"`
	SourceType      string  `json:"sourceType,omitempty"`
	Role            string  `json:"role,omitempty"`
	Path            string  `json:"path"`
	TimelineStart   float64 `json:"timelineStart"`
	TimelineEnd     float64 `json:"timelineEnd"`
	MasterStart     float64 `json:"masterStart,omitempty"`
	MasterEnd       float64 `json:"masterEnd,omitempty"`
	SourceStart     float64 `json:"sourceStart"`
	SourceEnd       float64 `json:"sourceEnd"`
	BaseTrackSlot   int     `json:"baseTrackSlot,omitempty"`
	SelectionReason string  `json:"selectionReason,omitempty"`
	DelaySeconds    float64 `json:"delaySeconds,omitempty"`
}

type multicamRenderResult struct {
	OutputPath          string
	Command             string
	Elapsed             time.Duration
	Shots               []shotSegment
	RenderSegments      []multicamRenderSegmentSummary
	TotalSeconds        float64
	PlanPath            string
	AudioTrimStart      float64
	AudioTrimEnd        float64
	PreviewMode         string
	PreviewWindowStart  float64
	PreviewWindowEnd    float64
	PreviewBoundary     float64
	TimingWarnings      []string
	AssemblyAICachePath string
	AssemblyAICacheUsed bool
	RenderTimingMode    string
	RenderAssemblyMode  string
	UniqueVideoInputs   int
	RenderSegmentCount  int
	FilterGraph         string
	RenderStatus        string
	RenderError         string
}

type compiledMulticamSegment struct {
	CameraIndex int
	Summary     multicamRenderSegmentSummary
}

type multicamFFmpegAssembly struct {
	Args              []string
	FilterGraph       string
	UsedSegments      []compiledMulticamSegment
	UniqueVideoInputs int
}

type syncMetrics struct {
	DelaySeconds      float64
	Confidence        float64
	VideoDuration     float64
	AudioDuration     float64
	ValidationWarning string
}

type executionPlan struct {
	Mode       string
	Executable string
	PrefixArgs []string
	Cleanup    func()
}

type videoStreamMeta struct {
	Width    int
	Height   int
	FPS      float64
	Duration float64
	Rotation float64
}

type multicamAnalysis struct {
	Path       string
	Source     string
	TrackSlot  int
	PartIndex  int
	SourceType string
	Role       string
	Metrics    syncMetrics
	Envelope   []float64
	Meta       videoStreamMeta
}

type shotSegment struct {
	CameraIndex int
	Start       float64
	End         float64
	MasterStart float64
	MasterEnd   float64
}

type AssemblyUploadRes struct {
	UploadURL string `json:"upload_url"`
	Error     string `json:"error"`
}

type AssemblyTranscriptRes struct {
	ID            string  `json:"id"`
	Status        string  `json:"status"`
	Error         string  `json:"error"`
	AudioDuration float64 `json:"audio_duration"`
}

type AssemblyUtterance struct {
	Speaker string         `json:"speaker"`
	Start   int            `json:"start"`
	End     int            `json:"end"`
	Text    string         `json:"text"`
	Words   []AssemblyWord `json:"words,omitempty"`
}

type AssemblyWord struct {
	Text    string `json:"text"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Speaker string `json:"speaker,omitempty"`
}

type AssemblyPollRes struct {
	Status        string              `json:"status"`
	Error         string              `json:"error"`
	Utterances    []AssemblyUtterance `json:"utterances"`
	AudioDuration float64             `json:"audio_duration"`
}

type assemblyTranscriptCacheConfig struct {
	SpeakerLabels     bool     `json:"speakerLabels"`
	SpeechModels      []string `json:"speechModels"`
	LanguageDetection bool     `json:"languageDetection"`
}

type assemblyTranscriptCache struct {
	Version          int                           `json:"version"`
	CreatedAt        string                        `json:"createdAt"`
	SourceAudioPath  string                        `json:"sourceAudioPath"`
	SourceSize       int64                         `json:"sourceSize"`
	SourceModifiedAt string                        `json:"sourceModifiedAt"`
	AssemblyConfig   assemblyTranscriptCacheConfig `json:"assemblyConfig"`
	AudioDuration    float64                       `json:"audioDuration,omitempty"`
	Utterances       []AssemblyUtterance           `json:"utterances"`
}

type assemblyTranscriptResult struct {
	Utterances    []AssemblyUtterance
	AudioDuration float64
	CachePath     string
	CacheUsed     bool
	CacheWarnings []string
}

func NewApp() *App {
	return NewAppWithAddr(defaultAddr)
}

func NewAppWithAddr(addr string) *App {
	ffmpegPath := findBinary("ffmpeg")
	ffprobePath := findBinary("ffprobe")
	if runtime.GOOS == "windows" {
		if tools, err := windowsbundle.EnsureStudioTools(); err == nil {
			if tools.FFmpeg != "" {
				ffmpegPath = tools.FFmpeg
			}
			if tools.FFprobe != "" {
				ffprobePath = tools.FFprobe
			}
		}
	}
	return &App{
		addr:        addr,
		ffmpegPath:  ffmpegPath,
		ffprobePath: ffprobePath,
	}
}

func findBinary(name string) string {
	exeDir := runtimeWorkspaceRoot()
	candidates := []string{filepath.Join(exeDir, name)}
	if runtime.GOOS == "windows" && filepath.Ext(name) == "" {
		candidates = append([]string{filepath.Join(exeDir, name+".exe")}, candidates...)
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return path
}

func newCommand(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	applyWindowsCommandAttrs(cmd)
	return cmd
}

func (a *App) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	a.mu.Lock()
	cmd := a.currentCmd
	cancel := a.currentTask
	a.mu.Unlock()
	if cancel == nil && (cmd == nil || cmd.Process == nil) {
		a.writeJSON(w, http.StatusOK, map[string]string{"status": "idle"})
		return
	}
	if cancel != nil {
		cancel()
	}
	if cmd != nil && cmd.Process != nil {
		if err := killCommandTree(cmd); err != nil {
			a.writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (a *App) Shutdown() {
	a.mu.Lock()
	cmd := a.currentCmd
	cancel := a.currentTask
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = killCommandTree(cmd)
}

func (a *App) beginCancelableTask() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.currentTask = cancel
	a.mu.Unlock()
	return ctx, cancel
}

func (a *App) endCancelableTask(cancel context.CancelFunc) {
	a.mu.Lock()
	if a.currentTask != nil {
		a.currentTask = nil
	}
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) handleAnalyzeMulticam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := a.ensureTools(); err != nil {
		a.writeError(w, http.StatusFailedDependency, err.Error())
		return
	}

	var req multicamAnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateExistingFile(req.MasterAudioPath, "masterAudioPath"); err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cameraPaths, parts := applyFlattenedMulticamParts(req.CameraPaths, req.CameraTracks)
	req.CameraPaths = cameraPaths
	if len(req.CameraPaths) == 0 {
		a.writeError(w, http.StatusBadRequest, "cameraPaths must contain at least one path")
		return
	}

	results := make([]multicamCameraResult, 0, len(req.CameraPaths))
	expectedStartByTrack := map[int]float64{}
	for index, path := range req.CameraPaths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		if err := validateExistingFile(path, "cameraPath"); err != nil {
			a.writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		part := partInfoForPath(path, parts, index)
		metrics, _, err := a.analyzeMulticamPartMetrics(path, req.MasterAudioPath, part, nil, expectedStartByTrack, req.AnalyzeSeconds, req.MaxLagSeconds)
		if err != nil {
			a.writeError(w, http.StatusBadRequest, fmt.Sprintf("%s: %v", path, err))
			return
		}
		result := multicamCameraResult{
			TrackIndex:     part.TrackIndex,
			TrackSlot:      part.TrackSlot,
			PartIndex:      part.PartIndex,
			FolderPath:     part.FolderPath,
			SourceType:     part.SourceType,
			Path:           path,
			DelaySeconds:   round(metrics.DelaySeconds, 3),
			DelayMs:        int(math.Round(metrics.DelaySeconds * 1000)),
			Confidence:     round(metrics.Confidence, 3),
			Duration:       round(metrics.VideoDuration, 2),
			CoverageStart:  round(metrics.DelaySeconds, 3),
			CoverageEnd:    round(metrics.DelaySeconds+metrics.VideoDuration, 3),
			Recommendation: describeDelay(metrics.DelaySeconds),
			SyncWarning:    metrics.ValidationWarning,
		}
		if part.SourceType == "horizontal-dual" {
			result.DetectedLeftSpeaker = defaultSpeakerSide(part.LeftSpeaker, "1")
			result.DetectedRightSpeaker = defaultSpeakerSide(part.RightSpeaker, "2")
			result.MappingConfidence = 1
		}
		results = append(results, multicamCameraResult{
			TrackIndex:           result.TrackIndex,
			TrackSlot:            result.TrackSlot,
			PartIndex:            result.PartIndex,
			FolderPath:           result.FolderPath,
			SourceType:           result.SourceType,
			Path:                 result.Path,
			DelaySeconds:         result.DelaySeconds,
			DelayMs:              result.DelayMs,
			Confidence:           result.Confidence,
			Duration:             result.Duration,
			CoverageStart:        result.CoverageStart,
			CoverageEnd:          result.CoverageEnd,
			Recommendation:       result.Recommendation,
			SyncWarning:          result.SyncWarning,
			DetectedLeftSpeaker:  result.DetectedLeftSpeaker,
			DetectedRightSpeaker: result.DetectedRightSpeaker,
			MappingConfidence:    result.MappingConfidence,
		})
	}

	results = normalizeMulticamPartChainResults(results)

	a.writeJSON(w, http.StatusOK, multicamAnalyzeResponse{
		MasterAudioPath: req.MasterAudioPath,
		Cameras:         results,
	})
}

func (a *App) handleExportMulticamPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := a.ensureTools(); err != nil {
		a.writeError(w, http.StatusFailedDependency, err.Error())
		return
	}

	var req multicamExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateExistingFile(req.MasterAudioPath, "masterAudioPath"); err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cameraPaths, parts := applyFlattenedMulticamParts(req.CameraPaths, req.CameraTracks)
	req.CameraPaths = cameraPaths
	req.MeasuredCameras = normalizeMulticamPartChainResults(req.MeasuredCameras)
	if len(req.CameraPaths) == 0 {
		a.writeError(w, http.StatusBadRequest, "cameraPaths must contain at least one path")
		return
	}

	preset := strings.TrimSpace(req.Preset)
	if preset == "" {
		preset = "medium"
	}
	crf := req.CRF
	if crf <= 0 {
		crf = 18
	}
	outputDir := strings.TrimSpace(req.OutputDir)

	planBackend, err := a.resolveExecutionPlan(req.ExecutionMode, req.RemoteAddress, req.RemoteSecret, req.RemoteClientPath, false)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	plans := make([]multicamExportPlan, 0, len(req.CameraPaths))
	expectedStartByTrack := map[int]float64{}
	for index, path := range req.CameraPaths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		if err := validateExistingFile(path, "cameraPath"); err != nil {
			a.writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		part := partInfoForPath(path, parts, index)
		metrics, _, err := a.analyzeMulticamPartMetrics(path, req.MasterAudioPath, part, req.MeasuredCameras, expectedStartByTrack, req.AnalyzeSeconds, req.MaxLagSeconds)
		if err != nil {
			a.writeError(w, http.StatusBadRequest, fmt.Sprintf("%s: %v", path, err))
			return
		}

		plan := buildCameraAlignPlan(path, metrics.DelaySeconds, outputDir, preset, crf, metrics.Confidence, planBackend)
		plan.TrackIndex = part.TrackIndex
		plan.TrackSlot = part.TrackSlot
		plan.PartIndex = part.PartIndex
		plan.SourceType = part.SourceType
		plans = append(plans, plan)
	}

	a.writeJSON(w, http.StatusOK, multicamExportResponse{
		MasterAudioPath: req.MasterAudioPath,
		OutputDir:       outputDir,
		Plans:           plans,
		Note:            "Эти команды готовят выровненные video-only mezzanine файлы по таймлайну мастер-аудио. Для финального монтажа затем подключай единый master audio отдельно.",
	})
}

func (a *App) handleRenderMulticam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := a.ensureTools(); err != nil {
		a.writeError(w, http.StatusFailedDependency, err.Error())
		return
	}

	var req multicamRenderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateExistingFile(req.MasterAudioPath, "masterAudioPath"); err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cameraPaths, _ := applyFlattenedMulticamParts(req.CameraPaths, req.CameraTracks)
	req.CameraPaths = cameraPaths
	if len(req.CameraPaths) == 0 {
		a.writeError(w, http.StatusBadRequest, "cameraPaths must contain at least one path")
		return
	}

	result, err := a.renderMulticam(req, nil)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	summaries := buildMulticamShotSummariesFromSegments(result.Shots, result.RenderSegments)

	a.writeJSON(w, http.StatusOK, multicamRenderResponse{
		OutputPath:          result.OutputPath,
		Duration:            result.Elapsed.String(),
		Command:             result.Command,
		Shots:               summaries,
		RenderSegments:      result.RenderSegments,
		TotalSeconds:        round(result.TotalSeconds, 3),
		PlanPath:            result.PlanPath,
		AudioTrimStart:      round(result.AudioTrimStart, 3),
		AudioTrimEnd:        round(result.AudioTrimEnd, 3),
		PreviewMode:         result.PreviewMode,
		PreviewWindowStart:  round(result.PreviewWindowStart, 3),
		PreviewWindowEnd:    round(result.PreviewWindowEnd, 3),
		PreviewBoundary:     round(result.PreviewBoundary, 3),
		TimingWarnings:      result.TimingWarnings,
		AssemblyAICachePath: result.AssemblyAICachePath,
		AssemblyAICacheUsed: result.AssemblyAICacheUsed,
		RenderTimingMode:    result.RenderTimingMode,
		RenderAssemblyMode:  result.RenderAssemblyMode,
		UniqueVideoInputs:   result.UniqueVideoInputs,
		RenderSegmentCount:  result.RenderSegmentCount,
	})
}

func (a *App) handleRenderMulticamStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := a.ensureTools(); err != nil {
		a.writeError(w, http.StatusFailedDependency, err.Error())
		return
	}

	var req multicamRenderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validateExistingFile(req.MasterAudioPath, "masterAudioPath"); err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cameraPaths, _ := applyFlattenedMulticamParts(req.CameraPaths, req.CameraTracks)
	req.CameraPaths = cameraPaths
	if len(req.CameraPaths) == 0 {
		a.writeError(w, http.StatusBadRequest, "cameraPaths must contain at least one path")
		return
	}

	streamJSON(w, func(send func(progressEvent)) {
		result, err := a.renderMulticam(req, send)
		if err != nil {
			send(progressEvent{
				Error:              err.Error(),
				PlanPath:           result.PlanPath,
				TimingWarnings:     result.TimingWarnings,
				RenderTimingMode:   result.RenderTimingMode,
				RenderAssemblyMode: result.RenderAssemblyMode,
				UniqueVideoInputs:  result.UniqueVideoInputs,
				RenderSegmentCount: result.RenderSegmentCount,
			})
			return
		}
		summaries := buildMulticamShotSummariesFromSegments(result.Shots, result.RenderSegments)
		send(progressEvent{
			Done:                true,
			OutputPath:          result.OutputPath,
			Duration:            result.Elapsed.String(),
			Command:             result.Command,
			Shots:               summaries,
			RenderSegments:      result.RenderSegments,
			TotalTime:           round(result.TotalSeconds, 3),
			PlanPath:            result.PlanPath,
			AudioTrimStart:      round(result.AudioTrimStart, 3),
			AudioTrimEnd:        round(result.AudioTrimEnd, 3),
			PreviewMode:         result.PreviewMode,
			PreviewWindowStart:  round(result.PreviewWindowStart, 3),
			PreviewWindowEnd:    round(result.PreviewWindowEnd, 3),
			PreviewBoundary:     round(result.PreviewBoundary, 3),
			TimingWarnings:      result.TimingWarnings,
			AssemblyAICachePath: result.AssemblyAICachePath,
			AssemblyAICacheUsed: result.AssemblyAICacheUsed,
			RenderTimingMode:    result.RenderTimingMode,
			RenderAssemblyMode:  result.RenderAssemblyMode,
			UniqueVideoInputs:   result.UniqueVideoInputs,
			RenderSegmentCount:  result.RenderSegmentCount,
			Message:             "render complete",
		})
	})
}

func buildMulticamRenderSegmentSummaries(shots []shotSegment, cameraPaths []string, measured []multicamCameraResult, parts []flattenedMulticamPart) []multicamRenderSegmentSummary {
	segments := make([]multicamRenderSegmentSummary, 0, len(shots))
	for _, shot := range shots {
		if shot.CameraIndex < 0 || shot.CameraIndex >= len(cameraPaths) {
			continue
		}
		path := strings.TrimSpace(cameraPaths[shot.CameraIndex])
		if path == "" {
			continue
		}
		part := partInfoForPath(path, parts, shot.CameraIndex)
		metrics, _ := measuredMetricsForPath(path, measured)
		masterStart, masterEnd := shotMasterTimes(shot)
		sourceStart := masterStart - metrics.DelaySeconds
		sourceEnd := masterEnd - metrics.DelaySeconds
		if sourceStart < 0 {
			sourceStart = 0
		}
		if sourceEnd < sourceStart {
			sourceEnd = sourceStart
		}
		role := part.Role
		if role == "" {
			role = "standard"
		}
		sourceType := part.SourceType
		if sourceType == "" {
			sourceType = "standard"
		}
		segments = append(segments, multicamRenderSegmentSummary{
			TrackIndex:      part.TrackIndex,
			TrackSlot:       part.TrackSlot,
			PartIndex:       part.PartIndex,
			SourceType:      sourceType,
			Role:            role,
			Path:            path,
			TimelineStart:   round(shot.Start, 3),
			TimelineEnd:     round(shot.End, 3),
			MasterStart:     round(masterStart, 3),
			MasterEnd:       round(masterEnd, 3),
			SourceStart:     round(sourceStart, 3),
			SourceEnd:       round(sourceEnd, 3),
			BaseTrackSlot:   part.TrackSlot,
			SelectionReason: multicamSelectionReason(part),
		})
	}
	return segments
}

func multicamSelectionReason(part flattenedMulticamPart) string {
	if part.SourceType == "horizontal-dual" {
		return "cam3-insert"
	}
	return "base-camera"
}

func shotMasterTimes(shot shotSegment) (float64, float64) {
	if shot.MasterEnd > shot.MasterStart {
		return shot.MasterStart, shot.MasterEnd
	}
	return shot.Start, shot.End
}

func resolveMulticamPreviewWindow(req multicamRenderRequest, analyses []multicamAnalysis, masterDuration float64) (float64, float64, float64, []string) {
	mode := strings.TrimSpace(strings.ToLower(req.PreviewMode))
	if req.PreviewSeconds <= 0 || masterDuration <= 0 {
		return 0, masterDuration, 0, nil
	}
	if mode != "cuts" {
		start := firstAvailableMulticamMasterStart(analyses)
		if start > masterDuration {
			start = 0
		}
		end := math.Min(masterDuration, start+req.PreviewSeconds)
		return start, end, 0, nil
	}

	boundary := firstMulticamPartBoundary(analyses)
	warnings := []string{}
	if boundary <= 0 {
		start := firstAvailableMulticamMasterStart(analyses)
		if start > masterDuration {
			start = 0
		}
		end := math.Min(masterDuration, start+req.PreviewSeconds)
		warnings = append(warnings, "previewMode=cuts: no part boundary found, falling back to preview from timeline start")
		return start, end, 0, warnings
	}

	halfWindow := req.PreviewSeconds / 2
	if halfWindow <= 0 {
		halfWindow = 120
	}
	start := boundary - halfWindow
	end := boundary + halfWindow
	if start < 0 {
		end = math.Min(masterDuration, end-start)
		start = 0
	}
	if end > masterDuration {
		start = math.Max(0, start-(end-masterDuration))
		end = masterDuration
	}
	if end <= start {
		end = math.Min(masterDuration, start+req.PreviewSeconds)
	}
	return start, end, boundary, warnings
}

func firstAvailableMulticamMasterStart(analyses []multicamAnalysis) float64 {
	best := math.MaxFloat64
	for _, camera := range analyses {
		if camera.Metrics.VideoDuration <= 0 && camera.Meta.Duration <= 0 {
			continue
		}
		start := camera.Metrics.DelaySeconds
		if start < 0 {
			start = 0
		}
		if start < best {
			best = start
		}
	}
	if best == math.MaxFloat64 {
		return 0
	}
	return best
}

func normalizeMulticamPartChainResults(results []multicamCameraResult) []multicamCameraResult {
	return results
}

func multicamPartChainWarnings(analyses []multicamAnalysis) []string {
	if len(analyses) == 0 {
		return nil
	}
	byTrack := map[int][]int{}
	for index, analysis := range analyses {
		if analysis.TrackSlot <= 0 || analysis.PartIndex <= 0 {
			continue
		}
		if normalizeMulticamSourceType(analysis.SourceType, analysis.TrackSlot) != "standard" {
			continue
		}
		duration := analysis.Meta.Duration
		if duration <= 0 {
			duration = analysis.Metrics.VideoDuration
		}
		if duration <= 0 {
			continue
		}
		byTrack[analysis.TrackSlot] = append(byTrack[analysis.TrackSlot], index)
	}

	warnings := []string{}
	for _, indexes := range byTrack {
		sort.Slice(indexes, func(i, j int) bool {
			return analyses[indexes[i]].PartIndex < analyses[indexes[j]].PartIndex
		})
		for i := 0; i < len(indexes)-1; i++ {
			currentIndex := indexes[i]
			nextIndex := indexes[i+1]
			current := analyses[currentIndex]
			next := analyses[nextIndex]
			if next.PartIndex != current.PartIndex+1 {
				continue
			}
			duration := current.Meta.Duration
			if duration <= 0 {
				duration = current.Metrics.VideoDuration
			}
			expectedNextDelay := current.Metrics.DelaySeconds + duration
			gap := next.Metrics.DelaySeconds - expectedNextDelay
			if math.Abs(gap) <= 30 {
				continue
			}
			warnings = append(warnings, fmt.Sprintf(
				"camera %d part gap between part %d and %d: %.3fs (kept measured offsets)",
				current.TrackSlot,
				current.PartIndex,
				next.PartIndex,
				gap,
			))
		}
	}
	return warnings
}

func firstMulticamPartBoundary(analyses []multicamAnalysis) float64 {
	best := math.MaxFloat64
	for _, camera := range analyses {
		if camera.PartIndex <= 1 {
			continue
		}
		boundary := camera.Metrics.DelaySeconds
		if boundary > 0 && boundary < best {
			best = boundary
		}
	}
	if best == math.MaxFloat64 {
		return 0
	}
	return best
}

func trimShotSegmentsToMasterWindow(shots []shotSegment, start, end float64) []shotSegment {
	if end <= start {
		return nil
	}
	trimmed := make([]shotSegment, 0, len(shots))
	for _, shot := range shots {
		masterStart, masterEnd := shotMasterTimes(shot)
		clampedStart := math.Max(masterStart, start)
		clampedEnd := math.Min(masterEnd, end)
		if clampedEnd <= clampedStart {
			continue
		}
		trimmed = append(trimmed, shotSegment{
			CameraIndex: shot.CameraIndex,
			Start:       clampedStart,
			End:         clampedEnd,
			MasterStart: clampedStart,
			MasterEnd:   clampedEnd,
		})
	}
	return trimmed
}

func (a *App) analyzeMulticamPartMetrics(path, masterAudioPath string, part flattenedMulticamPart, measured []multicamCameraResult, expectedStartByTrack map[int]float64, analyzeSeconds, maxLagSeconds float64) (syncMetrics, bool, error) {
	if maxLagSeconds <= 0 {
		maxLagSeconds = defaultMulticamMaxLag
	}
	trackSlot := part.TrackSlot
	if trackSlot <= 0 {
		trackSlot = part.TrackIndex + 1
	}
	expectedStart, hasExpectedStart := expectedStartByTrack[trackSlot]

	if metrics, ok := measuredMetricsForPart(path, trackSlot, part.PartIndex, measured); ok {
		if duration, err := a.probeDuration(path); err == nil && duration > 0 {
			metrics.VideoDuration = duration
		}
		if !hasExpectedStart || part.PartIndex <= 1 || metrics.DelaySeconds >= expectedStart-maxLagSeconds {
			expectedStartByTrack[trackSlot] = math.Max(expectedStart, metrics.DelaySeconds+metrics.VideoDuration)
			return metrics, true, nil
		}
	}

	var (
		metrics syncMetrics
		err     error
	)
	if hasExpectedStart && part.PartIndex > 1 {
		metrics, err = a.analyzeSyncAroundMaster(path, masterAudioPath, expectedStart, analyzeSeconds, maxLagSeconds)
	} else {
		metrics, err = a.analyzeSync(path, masterAudioPath, analyzeSeconds, maxLagSeconds)
	}
	if err != nil {
		return syncMetrics{}, false, err
	}
	expectedStartByTrack[trackSlot] = math.Max(expectedStart, metrics.DelaySeconds+metrics.VideoDuration)
	return metrics, false, nil
}

func compileMulticamTiming(shots []shotSegment, cameras []multicamAnalysis) ([]shotSegment, []compiledMulticamSegment, float64, float64, float64, []string) {
	compiledShots := make([]shotSegment, 0, len(shots))
	compiledSegments := make([]compiledMulticamSegment, 0, len(shots))
	warnings := []string{}
	outputCursor := 0.0
	audioTrimStart := 0.0
	audioTrimEnd := 0.0

	for _, shot := range shots {
		if shot.CameraIndex < 0 || shot.CameraIndex >= len(cameras) {
			warnings = append(warnings, fmt.Sprintf("skip segment with invalid camera index %d", shot.CameraIndex+1))
			continue
		}
		camera := cameras[shot.CameraIndex]
		masterStart, masterEnd := shotMasterTimes(shot)
		sourceStart := masterStart - camera.Metrics.DelaySeconds
		sourceEnd := masterEnd - camera.Metrics.DelaySeconds

		if sourceStart < 0 {
			masterStart -= sourceStart
			sourceStart = 0
			warnings = append(warnings, fmt.Sprintf("%s: clamped negative source start to 0", camera.Source))
		}
		if camera.Meta.Duration > 0 && sourceEnd > camera.Meta.Duration {
			delta := sourceEnd - camera.Meta.Duration
			masterEnd -= delta
			sourceEnd = camera.Meta.Duration
			warnings = append(warnings, fmt.Sprintf("%s: clamped source end to probed duration", camera.Source))
		}
		if sourceEnd <= sourceStart || masterEnd <= masterStart {
			warnings = append(warnings, fmt.Sprintf("%s: skipped empty timing segment", camera.Source))
			continue
		}
		if camera.PartIndex <= 1 && sourceStart > 0.5 && math.Abs(masterStart-camera.Metrics.DelaySeconds) <= 0.5 {
			warnings = append(warnings, fmt.Sprintf("%s: first-part segment starts %.3fs into source at camera coverage start; check edit-list/timecode interpretation", camera.Source, sourceStart))
		}

		sourceDuration := sourceEnd - sourceStart
		masterDuration := masterEnd - masterStart
		if math.Abs(sourceDuration-masterDuration) > 0.02 {
			warnings = append(warnings, fmt.Sprintf("%s: source/audio duration mismatch %.3fs vs %.3fs", camera.Source, sourceDuration, masterDuration))
		}
		if len(compiledSegments) > 0 {
			previousMasterEnd := compiledSegments[len(compiledSegments)-1].Summary.MasterEnd
			delta := masterStart - previousMasterEnd
			if math.Abs(delta) > 0.03 {
				warnings = append(warnings, fmt.Sprintf("master timeline discontinuity before %s: %.3fs", camera.Source, delta))
			}
		}

		outputStart := outputCursor
		outputEnd := outputCursor + masterDuration
		outputCursor = outputEnd
		if len(compiledSegments) == 0 {
			audioTrimStart = masterStart
		}
		audioTrimEnd = masterEnd

		role := strings.TrimSpace(camera.Role)
		if role == "" {
			role = "standard"
		}
		sourceType := strings.TrimSpace(camera.SourceType)
		if sourceType == "" {
			sourceType = "standard"
		}

		compiledShot := shotSegment{
			CameraIndex: shot.CameraIndex,
			Start:       outputStart,
			End:         outputEnd,
			MasterStart: masterStart,
			MasterEnd:   masterEnd,
		}
		compiledShots = append(compiledShots, compiledShot)
		compiledSegments = append(compiledSegments, compiledMulticamSegment{
			CameraIndex: shot.CameraIndex,
			Summary: multicamRenderSegmentSummary{
				TrackIndex:      camera.TrackSlot - 1,
				TrackSlot:       camera.TrackSlot,
				PartIndex:       camera.PartIndex,
				SourceType:      sourceType,
				Role:            role,
				Path:            camera.Source,
				TimelineStart:   round(outputStart, 3),
				TimelineEnd:     round(outputEnd, 3),
				MasterStart:     round(masterStart, 3),
				MasterEnd:       round(masterEnd, 3),
				SourceStart:     round(sourceStart, 3),
				SourceEnd:       round(sourceEnd, 3),
				BaseTrackSlot:   camera.TrackSlot,
				SelectionReason: multicamSelectionReason(flattenedMulticamPart{SourceType: sourceType}),
				DelaySeconds:    round(camera.Metrics.DelaySeconds, 3),
			},
		})
	}

	return compiledShots, compiledSegments, outputCursor, audioTrimStart, audioTrimEnd, warnings
}

func buildMulticamShotSummaries(shots []shotSegment) []multicamShotSummary {
	return buildMulticamShotSummariesFromSegments(shots, nil)
}

func buildMulticamShotSummariesFromSegments(shots []shotSegment, renderSegments []multicamRenderSegmentSummary) []multicamShotSummary {
	summaries := make([]multicamShotSummary, 0, len(shots))
	for index, shot := range shots {
		cameraIndex := shot.CameraIndex + 1
		if index < len(renderSegments) && renderSegments[index].TrackSlot > 0 {
			cameraIndex = renderSegments[index].TrackSlot
		}
		summaries = append(summaries, multicamShotSummary{
			CameraIndex: cameraIndex,
			Start:       round(shot.Start, 3),
			End:         round(shot.End, 3),
		})
	}
	return summaries
}

func writeMulticamRenderPlan(result multicamRenderResult) (string, error) {
	if strings.TrimSpace(result.OutputPath) == "" {
		return "", errors.New("missing output path")
	}
	ext := filepath.Ext(result.OutputPath)
	base := strings.TrimSuffix(result.OutputPath, ext)
	planPath := base + "_plan.json"
	payload := struct {
		GeneratedAt         string                         `json:"generatedAt"`
		OutputPath          string                         `json:"outputPath"`
		Command             string                         `json:"command,omitempty"`
		TotalSeconds        float64                        `json:"totalSeconds"`
		AudioTrimStart      float64                        `json:"audioTrimStart"`
		AudioTrimEnd        float64                        `json:"audioTrimEnd"`
		PreviewMode         string                         `json:"previewMode,omitempty"`
		PreviewWindowStart  float64                        `json:"previewWindowStart,omitempty"`
		PreviewWindowEnd    float64                        `json:"previewWindowEnd,omitempty"`
		PreviewBoundary     float64                        `json:"previewBoundary,omitempty"`
		TimingWarnings      []string                       `json:"timingWarnings,omitempty"`
		AssemblyAICachePath string                         `json:"assemblyAiCachePath,omitempty"`
		AssemblyAICacheUsed bool                           `json:"assemblyAiCacheUsed"`
		RenderTimingMode    string                         `json:"renderTimingMode,omitempty"`
		RenderAssemblyMode  string                         `json:"renderAssemblyMode,omitempty"`
		UniqueVideoInputs   int                            `json:"uniqueVideoInputs,omitempty"`
		RenderSegmentCount  int                            `json:"renderSegmentCount,omitempty"`
		RenderStatus        string                         `json:"renderStatus,omitempty"`
		RenderError         string                         `json:"renderError,omitempty"`
		FilterGraph         string                         `json:"filterGraph,omitempty"`
		Shots               []multicamShotSummary          `json:"shots"`
		RenderSegments      []multicamRenderSegmentSummary `json:"renderSegments"`
		TimingContract      string                         `json:"timingContract"`
	}{
		GeneratedAt:         time.Now().Format(time.RFC3339),
		OutputPath:          result.OutputPath,
		Command:             result.Command,
		TotalSeconds:        round(result.TotalSeconds, 3),
		AudioTrimStart:      round(result.AudioTrimStart, 3),
		AudioTrimEnd:        round(result.AudioTrimEnd, 3),
		PreviewMode:         result.PreviewMode,
		PreviewWindowStart:  round(result.PreviewWindowStart, 3),
		PreviewWindowEnd:    round(result.PreviewWindowEnd, 3),
		PreviewBoundary:     round(result.PreviewBoundary, 3),
		TimingWarnings:      result.TimingWarnings,
		AssemblyAICachePath: result.AssemblyAICachePath,
		AssemblyAICacheUsed: result.AssemblyAICacheUsed,
		RenderTimingMode:    result.RenderTimingMode,
		RenderAssemblyMode:  result.RenderAssemblyMode,
		UniqueVideoInputs:   result.UniqueVideoInputs,
		RenderSegmentCount:  result.RenderSegmentCount,
		RenderStatus:        result.RenderStatus,
		RenderError:         result.RenderError,
		FilterGraph:         result.FilterGraph,
		Shots:               buildMulticamShotSummariesFromSegments(result.Shots, result.RenderSegments),
		RenderSegments:      result.RenderSegments,
		TimingContract:      "timelineStart/timelineEnd are compact output time; masterStart/masterEnd are absolute master-audio time; sourceStart/sourceEnd = master time - part offset; each video segment is paired with its own master-audio trim before concat.",
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(planPath, data, 0644); err != nil {
		return "", err
	}
	return planPath, nil
}

func (a *App) analyzeSync(videoPath, audioPath string, analyzeSeconds, maxLagSeconds float64) (syncMetrics, error) {
	return a.analyzeSyncInWindow(videoPath, audioPath, 0, analyzeSeconds, maxLagSeconds, false)
}

func (a *App) analyzeSyncAroundMaster(videoPath, audioPath string, masterStartHint, analyzeSeconds, maxLagSeconds float64) (syncMetrics, error) {
	return a.analyzeSyncInWindow(videoPath, audioPath, masterStartHint, analyzeSeconds, maxLagSeconds, true)
}

func (a *App) analyzeSyncInWindow(videoPath, audioPath string, masterStartHint, analyzeSeconds, maxLagSeconds float64, useMasterHint bool) (syncMetrics, error) {
	stagedVideoPath, cleanupVideo, err := stageInputPathForWindows(videoPath)
	if err != nil {
		return syncMetrics{}, err
	}
	defer cleanupVideo()

	stagedAudioPath, cleanupAudio, err := stageInputPathForWindows(audioPath)
	if err != nil {
		return syncMetrics{}, err
	}
	defer cleanupAudio()

	if analyzeSeconds <= 0 {
		analyzeSeconds = defaultAnalyzeSeconds
	}
	if maxLagSeconds <= 0 {
		maxLagSeconds = defaultMaxLagSeconds
	}

	videoDuration, err := a.probeDuration(stagedVideoPath)
	if err != nil {
		return syncMetrics{}, fmt.Errorf("ffprobe video: %w", err)
	}
	audioDuration, err := a.probeDuration(stagedAudioPath)
	if err != nil {
		return syncMetrics{}, fmt.Errorf("ffprobe audio: %w", err)
	}

	windowDuration := minFloat(minFloat(videoDuration, audioDuration), analyzeSeconds)
	if windowDuration <= 1 {
		return syncMetrics{}, errors.New("files are too short for analysis")
	}

	audioStart, audioWindowDuration := syncAnalysisAudioWindow(audioDuration, windowDuration, masterStartHint, maxLagSeconds, useMasterHint)
	if useMasterHint && audioWindowDuration <= 1 {
		return syncMetrics{}, errors.New("master audio window is too short for analysis")
	}

	videoEnv, err := a.extractLegacyEnvelope(stagedVideoPath, windowDuration)
	if err != nil {
		return syncMetrics{}, fmt.Errorf("extract video audio: %w", err)
	}
	audioEnv, err := a.extractLegacyEnvelopeRange(stagedAudioPath, audioStart, audioWindowDuration)
	if err != nil {
		return syncMetrics{}, fmt.Errorf("extract master audio: %w", err)
	}
	if len(videoEnv) == 0 || len(audioEnv) == 0 {
		return syncMetrics{}, errors.New("not enough audio signal to analyze")
	}
	legacyDelay := findLegacyDelay(audioEnv, videoEnv)
	delaySec := audioStart + legacyDelay
	confidence := 0.75
	validationWarning := ""

	videoPCM, err := a.extractPCM(stagedVideoPath, windowDuration)
	if err == nil {
		audioPCM, err := a.extractPCMRange(stagedAudioPath, audioStart, audioWindowDuration)
		if err == nil {
			coarseVideo := buildEnvelope(videoPCM, coarseWindowSamples)
			coarseAudio := buildEnvelope(audioPCM, coarseWindowSamples)
			fineVideo := buildEnvelope(videoPCM, fineWindowSamples)
			fineAudio := buildEnvelope(audioPCM, fineWindowSamples)

			if len(coarseVideo) > 0 && len(coarseAudio) > 0 && len(fineVideo) > 0 && len(fineAudio) > 0 {
				normalizeInPlace(coarseVideo)
				normalizeInPlace(coarseAudio)
				normalizeInPlace(fineVideo)
				normalizeInPlace(fineAudio)

				coarseStepSec := float64(coarseWindowSamples) / float64(defaultSampleRate)
				fineStepSec := float64(fineWindowSamples) / float64(defaultSampleRate)

				legacyCoarseCenter := int(math.Round(legacyDelay / coarseStepSec))
				hybridCoarseRadius := int(math.Round(0.6 / coarseStepSec))
				coarseLag, coarseScore := bestLagAround(coarseAudio, coarseVideo, legacyCoarseCenter, hybridCoarseRadius)

				legacyFineCenter := int(math.Round(legacyDelay / fineStepSec))
				coarseAsFineCenter := int(math.Round((float64(coarseLag) * coarseStepSec) / fineStepSec))
				fineCenter := legacyFineCenter
				if math.Abs(float64(coarseAsFineCenter-legacyFineCenter))*fineStepSec <= 0.25 {
					fineCenter = coarseAsFineCenter
				}
				hybridFineRadius := int(math.Round(0.18 / fineStepSec))
				fineLag, fineScore := bestLagAround(fineAudio, fineVideo, fineCenter, hybridFineRadius)
				modernDelay := audioStart + float64(fineLag)*fineStepSec

				legacyDelay = audioStart + legacyDelay
				delta := math.Abs(modernDelay - legacyDelay)
				if delta <= 0.12 {
					delaySec = (legacyDelay * 0.7) + (modernDelay * 0.3)
					confidence = 0.92
				} else if delta <= 0.25 && math.Abs(fineScore) > math.Abs(coarseScore)*0.85 {
					delaySec = (legacyDelay * 0.85) + (modernDelay * 0.15)
					confidence = 0.84
				} else {
					delaySec = legacyDelay
					confidence = 0.68
				}

				refinedDelay, validationConfidence, warning, ok := validateSyncDelayConsensus(coarseAudio, coarseVideo, audioStart, delaySec, coarseStepSec)
				if ok {
					delaySec = refinedDelay
					if validationConfidence < confidence {
						confidence = validationConfidence
					}
				}
				if warning != "" {
					validationWarning = warning
					if confidence > validationConfidence {
						confidence = validationConfidence
					}
				}
			}
		}
	}

	return syncMetrics{
		DelaySeconds:      round(delaySec, 3),
		Confidence:        round(confidence, 3),
		VideoDuration:     videoDuration,
		AudioDuration:     audioDuration,
		ValidationWarning: validationWarning,
	}, nil
}

func syncAnalysisAudioWindow(audioDuration, windowDuration, masterStartHint, maxLagSeconds float64, useMasterHint bool) (float64, float64) {
	audioStart := 0.0
	audioWindowDuration := windowDuration
	if useMasterHint {
		audioStart = math.Max(0, masterStartHint-maxLagSeconds)
		audioWindowDuration = windowDuration + maxLagSeconds
		if masterStartHint >= maxLagSeconds {
			audioWindowDuration += maxLagSeconds
		} else {
			audioWindowDuration += masterStartHint
		}
		if audioStart+audioWindowDuration > audioDuration {
			audioWindowDuration = audioDuration - audioStart
		}
		return audioStart, audioWindowDuration
	}
	if maxLagSeconds > 0 {
		audioWindowDuration = minFloat(audioDuration, windowDuration+maxLagSeconds)
		if audioWindowDuration <= windowDuration {
			audioWindowDuration = windowDuration
		}
	}
	return audioStart, audioWindowDuration
}

type syncConsensusCandidate struct {
	SourceStart float64
	Delay       float64
	Score       float64
}

func validateSyncDelayConsensus(reference, candidate []float64, audioStart, initialDelay, stepSec float64) (float64, float64, string, bool) {
	if len(reference) == 0 || len(candidate) == 0 || stepSec <= 0 {
		return initialDelay, 0.55, "", false
	}
	videoSeconds := float64(len(candidate)) * stepSec
	if videoSeconds < 90 {
		return initialDelay, 0.75, "", false
	}

	windowSec := 45.0
	if videoSeconds < 150 {
		windowSec = 30
	}
	windowBins := int(math.Round(windowSec / stepSec))
	if windowBins <= 8 || windowBins >= len(candidate) {
		return initialDelay, 0.75, "", false
	}

	starts := []float64{0, videoSeconds * 0.33, videoSeconds * 0.66}
	if videoSeconds >= 240 {
		starts = []float64{0, videoSeconds * 0.25, videoSeconds * 0.5, videoSeconds * 0.75}
	}
	lagStep := int(math.Round(0.25 / stepSec))
	if lagStep < 1 {
		lagStep = 1
	}

	candidates := make([]syncConsensusCandidate, 0, len(starts))
	initialLag := int(math.Round((initialDelay - audioStart) / stepSec))
	initialMatches := 0
	for _, startSec := range starts {
		startBin := int(math.Round(startSec / stepSec))
		if startBin < 0 {
			startBin = 0
		}
		if startBin+windowBins > len(candidate) {
			startBin = len(candidate) - windowBins
		}
		if startBin < 0 {
			continue
		}
		initialScore := scoreLagRange(reference, candidate, initialLag, startBin, startBin+windowBins)
		if initialScore >= syncConsensusMinScore {
			initialMatches++
		}

		bestLag := 0
		bestScore := -math.MaxFloat64
		maxLag := len(reference) - (startBin + windowBins)
		for lag := 0; lag <= maxLag; lag += lagStep {
			score := scoreLagRange(reference, candidate, lag, startBin, startBin+windowBins)
			if score > bestScore {
				bestScore = score
				bestLag = lag
			}
		}
		if bestScore <= -math.MaxFloat64/2 {
			continue
		}
		candidates = append(candidates, syncConsensusCandidate{
			SourceStart: float64(startBin) * stepSec,
			Delay:       audioStart + float64(bestLag)*stepSec,
			Score:       bestScore,
		})
	}
	if len(candidates) < 2 {
		return initialDelay, 0.55, "sync validation skipped: not enough audio windows", false
	}

	sort.Slice(candidates, func(i, j int) bool {
		if math.Abs(candidates[i].Score-candidates[j].Score) > 0.0001 {
			return candidates[i].Score > candidates[j].Score
		}
		return math.Abs(candidates[i].Delay-initialDelay) < math.Abs(candidates[j].Delay-initialDelay)
	})

	const clusterTolerance = 8.0
	bestCluster := []syncConsensusCandidate(nil)
	bestClusterScore := -math.MaxFloat64
	for _, seed := range candidates {
		cluster := []syncConsensusCandidate{}
		var scoreSum float64
		for _, candidate := range candidates {
			if math.Abs(candidate.Delay-seed.Delay) <= clusterTolerance {
				cluster = append(cluster, candidate)
				scoreSum += candidate.Score
			}
		}
		if len(cluster) > len(bestCluster) || (len(cluster) == len(bestCluster) && scoreSum > bestClusterScore) {
			bestCluster = cluster
			bestClusterScore = scoreSum
		}
	}

	if initialMatches >= 2 {
		return initialDelay, 0.92, "", false
	}

	if len(bestCluster) >= 2 {
		var weightedDelay float64
		var weightSum float64
		for _, candidate := range bestCluster {
			weight := math.Max(candidate.Score, 0.01)
			weightedDelay += candidate.Delay * weight
			weightSum += weight
		}
		if weightSum > 0 {
			refined := weightedDelay / weightSum
			if math.Abs(refined-initialDelay) > clusterTolerance {
				warning := fmt.Sprintf("sync offset refined by multi-window consensus: %.3fs -> %.3fs", initialDelay, refined)
				return refined, 0.74, warning, true
			}
		}
	}

	if len(candidates) > 0 && math.Abs(candidates[0].Delay-initialDelay) > clusterTolerance {
		warning := fmt.Sprintf("sync offset replaced by strongest multi-window candidate: %.3fs -> %.3fs; candidates: %s", initialDelay, candidates[0].Delay, syncConsensusCandidateSummary(candidates))
		return candidates[0].Delay, 0.62, warning, true
	}

	if len(candidates) > 0 {
		warning := fmt.Sprintf("sync offset has weak multi-window support; candidates: %s", syncConsensusCandidateSummary(candidates))
		return initialDelay, 0.62, warning, false
	}

	return initialDelay, 0.55, "sync offset is not stable across source windows", false
}

func syncConsensusCandidateSummary(candidates []syncConsensusCandidate) string {
	summary := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		summary = append(summary, fmt.Sprintf("%.1fs@%.2f", candidate.Delay, candidate.Score))
	}
	return strings.Join(summary, ", ")
}

func scoreLagRange(reference, candidate []float64, lag, start, end int) float64 {
	if start < 0 {
		start = 0
	}
	if end > len(candidate) {
		end = len(candidate)
	}
	if end-start <= 8 {
		return -math.MaxFloat64
	}
	refStart := start + lag
	refEnd := end + lag
	if refStart < 0 || refEnd > len(reference) {
		return -math.MaxFloat64
	}

	var sum float64
	var normRef float64
	var normCand float64
	for i := start; i < end; i++ {
		ref := reference[i+lag]
		cand := candidate[i]
		sum += ref * cand
		normRef += ref * ref
		normCand += cand * cand
	}
	if normRef == 0 || normCand == 0 {
		return -math.MaxFloat64
	}
	return sum / math.Sqrt(normRef*normCand)
}

func (a *App) extractLegacyEnvelope(path string, duration float64) ([]float64, error) {
	return a.extractLegacyEnvelopeRange(path, 0, duration)
}

func (a *App) extractLegacyEnvelopeRange(path string, start, duration float64) ([]float64, error) {
	args := []string{
		"-v", "error",
	}
	if start > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", start))
	}
	args = append(args,
		"-t", fmt.Sprintf("%.3f", duration),
		"-i", path,
		"-vn",
		"-sn",
		"-dn",
		"-ac", "1",
		"-ar", "8000",
		"-f", "s16le",
		"pipe:1",
	)
	cmd := newCommand(a.ffmpegPath, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}

	data := stdout.Bytes()
	if len(data) < 2 {
		return nil, errors.New("ffmpeg returned empty audio stream")
	}

	envelope := make([]float64, 0, len(data)/160+1)
	var sum float64
	var count int
	for i := 0; i < len(data)-1; i += 2 {
		sample := int16(binary.LittleEndian.Uint16(data[i : i+2]))
		sum += math.Abs(float64(sample))
		count++
		if count == 80 {
			envelope = append(envelope, sum/80.0)
			sum = 0
			count = 0
		}
	}
	if len(envelope) == 0 {
		return nil, errors.New("empty envelope")
	}
	var total float64
	for _, value := range envelope {
		total += value
	}
	mean := total / float64(len(envelope))
	for i := range envelope {
		envelope[i] -= mean
	}
	return envelope, nil
}

func findLegacyDelay(envA, envV []float64) float64 {
	if len(envA) == 0 || len(envV) == 0 {
		return 0
	}

	step := 10
	lenALow := len(envA) / step
	envALow := make([]float64, lenALow)
	for i := 0; i < lenALow; i++ {
		var sum float64
		for j := 0; j < step; j++ {
			sum += envA[i*step+j]
		}
		envALow[i] = sum / float64(step)
	}

	lenVLow := len(envV) / step
	envVLow := make([]float64, lenVLow)
	for i := 0; i < lenVLow; i++ {
		var sum float64
		for j := 0; j < step; j++ {
			sum += envV[i*step+j]
		}
		envVLow[i] = sum / float64(step)
	}

	maxCorrLow := -1e10
	bestDelayLow := 0
	startKLow := -(lenVLow - 1)
	endKLow := lenALow - 1
	for k := startKLow; k <= endKLow; k++ {
		startI := 0
		if k > 0 {
			startI = k
		}
		endI := lenALow
		if lenVLow+k < lenALow {
			endI = lenVLow + k
		}
		var sum float64
		for i := startI; i < endI; i++ {
			sum += envALow[i] * envVLow[i-k]
		}
		if sum > maxCorrLow {
			maxCorrLow = sum
			bestDelayLow = k
		}
	}

	approxDelay := bestDelayLow * step
	window := 200
	maxCorr := -1e10
	bestDelay := approxDelay
	startK := approxDelay - window
	if startK < -(len(envV) - 1) {
		startK = -(len(envV) - 1)
	}
	endK := approxDelay + window
	if endK > len(envA)-1 {
		endK = len(envA) - 1
	}
	for k := startK; k <= endK; k++ {
		startI := 0
		if k > 0 {
			startI = k
		}
		endI := len(envA)
		if len(envV)+k < len(envA) {
			endI = len(envV) + k
		}
		var sum float64
		for i := startI; i < endI; i++ {
			sum += envA[i] * envV[i-k]
		}
		if sum > maxCorr {
			maxCorr = sum
			bestDelay = k
		}
	}

	return float64(bestDelay) / 100.0
}

func (a *App) extractPCM(path string, duration float64) ([]int16, error) {
	return a.extractPCMRange(path, 0, duration)
}

func (a *App) extractPCMRange(path string, start, duration float64) ([]int16, error) {
	args := []string{
		"-v", "error",
	}
	if start > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", start))
	}
	args = append(args,
		"-t", fmt.Sprintf("%.3f", duration),
		"-i", path,
		"-vn",
		"-sn",
		"-dn",
		"-ac", "1",
		"-ar", strconv.Itoa(defaultSampleRate),
		"-f", "s16le",
		"pipe:1",
	)
	cmd := newCommand(a.ffmpegPath, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}

	data := stdout.Bytes()
	if len(data) < 2 {
		return nil, errors.New("ffmpeg returned empty audio stream")
	}
	samples := make([]int16, len(data)/2)
	for i := 0; i < len(samples); i++ {
		samples[i] = int16(binary.LittleEndian.Uint16(data[i*2 : i*2+2]))
	}
	return samples, nil
}

func buildEnvelope(samples []int16, window int) []float64 {
	if window <= 0 || len(samples) < window {
		return nil
	}
	count := len(samples) / window
	env := make([]float64, 0, count)
	for i := 0; i < count; i++ {
		start := i * window
		end := start + window
		var sum float64
		for _, sample := range samples[start:end] {
			sum += math.Abs(float64(sample))
		}
		env = append(env, sum/float64(window))
	}
	return env
}

func normalizeInPlace(values []float64) {
	if len(values) == 0 {
		return
	}
	var mean float64
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))

	var energy float64
	for i := range values {
		values[i] -= mean
		energy += values[i] * values[i]
	}
	if energy == 0 {
		return
	}
	scale := math.Sqrt(energy / float64(len(values)))
	if scale == 0 {
		return
	}
	for i := range values {
		values[i] /= scale
	}
}

func bestLag(reference, candidate []float64, maxLag int) (int, float64) {
	return bestLagAround(reference, candidate, 0, maxLag)
}

func bestLagAround(reference, candidate []float64, center, radius int) (int, float64) {
	bestLag := center
	bestScore := -math.MaxFloat64
	for lag := center - radius; lag <= center+radius; lag++ {
		score := scoreLag(reference, candidate, lag)
		if score > bestScore {
			bestScore = score
			bestLag = lag
		}
	}
	return bestLag, bestScore
}

func scoreLag(reference, candidate []float64, lag int) float64 {
	start := 0
	if lag > 0 {
		start = lag
	}
	end := len(reference)
	if len(candidate)+lag < end {
		end = len(candidate) + lag
	}
	if lag < 0 {
		start = 0
		end = minInt(len(reference), len(candidate)+lag)
	}
	if end-start <= 8 {
		return -math.MaxFloat64
	}

	var sum float64
	var normRef float64
	var normCand float64
	for i := start; i < end; i++ {
		j := i - lag
		ref := reference[i]
		cand := candidate[j]
		sum += ref * cand
		normRef += ref * ref
		normCand += cand * cand
	}
	if normRef == 0 || normCand == 0 {
		return -math.MaxFloat64
	}
	return sum / math.Sqrt(normRef*normCand)
}

func (a *App) renderMulticam(req multicamRenderRequest, send func(progressEvent)) (multicamRenderResult, error) {
	backend, err := a.resolveExecutionPlan(req.ExecutionMode, req.RemoteAddress, req.RemoteSecret, req.RemoteClientPath, true)
	if err != nil {
		return multicamRenderResult{}, err
	}
	if backend.Cleanup != nil {
		defer backend.Cleanup()
	}

	preset := strings.TrimSpace(req.Preset)
	if preset == "" {
		preset = "medium"
	}
	crf := req.CRF
	if crf <= 0 {
		crf = 18
	}
	shotWindow := req.ShotWindowSeconds
	if shotWindow <= 0 {
		shotWindow = 1.0
	}
	minShot := req.MinShotSeconds
	if minShot <= 0 {
		minShot = 2.5
	}
	outputPath := resolveMulticamOutputPath(req.MasterAudioPath, req.OutputPath)
	stagingRoot := ensureOutputStagingRoot(filepath.Dir(outputPath))
	stagedMasterAudioPath, cleanupMasterAudio, err := stageInputPathForWindowsInDir(req.MasterAudioPath, stagingRoot)
	if err != nil {
		return multicamRenderResult{}, err
	}
	defer cleanupMasterAudio()

	stagedOutputPath, finalizeOutput, cleanupOutput, err := stageAtomicMulticamOutputPath(outputPath, stagingRoot)
	if err != nil {
		return multicamRenderResult{}, err
	}
	defer cleanupOutput()
	cameraPaths, parts := applyFlattenedMulticamParts(req.CameraPaths, req.CameraTracks)
	req.CameraPaths = cameraPaths
	req.MeasuredCameras = normalizeMulticamPartChainResults(req.MeasuredCameras)
	req.PrimaryCamera = 1
	req.EditMode = "ai"
	primaryIndex := req.PrimaryCamera - 1
	if primaryIndex < 0 || primaryIndex >= len(req.CameraPaths) {
		primaryIndex = 0
	}

	analyses := make([]multicamAnalysis, 0, len(req.CameraPaths))
	analysisTimingWarnings := []string{}
	expectedStartByTrack := map[int]float64{}
	for index, path := range req.CameraPaths {
		originalPath := strings.TrimSpace(path)
		if originalPath == "" {
			continue
		}
		if err := validateExistingFile(originalPath, "cameraPath"); err != nil {
			return multicamRenderResult{}, err
		}
		part := partInfoForPath(originalPath, parts, index)
		metrics, _, err := a.analyzeMulticamPartMetrics(originalPath, req.MasterAudioPath, part, req.MeasuredCameras, expectedStartByTrack, req.AnalyzeSeconds, req.MaxLagSeconds)
		if err != nil {
			return multicamRenderResult{}, fmt.Errorf("%s: %w", originalPath, err)
		}
		if strings.TrimSpace(metrics.ValidationWarning) != "" {
			analysisTimingWarnings = append(analysisTimingWarnings, fmt.Sprintf("%s: %s", originalPath, metrics.ValidationWarning))
		}
		renderPath, cleanupRenderPath, err := stageInputPathForWindowsInDir(originalPath, stagingRoot)
		if err != nil {
			return multicamRenderResult{}, err
		}
		envelope, err := a.extractEnvelope(renderPath, metrics.VideoDuration)
		if err != nil {
			cleanupRenderPath()
			return multicamRenderResult{}, fmt.Errorf("%s: %w", originalPath, err)
		}
		meta, err := a.probeVideoStream(renderPath)
		if err != nil {
			meta = videoStreamMeta{Width: 1920, Height: 1080, FPS: 25, Duration: metrics.VideoDuration}
		}
		if meta.Duration <= 0 {
			meta.Duration = metrics.VideoDuration
		}
		analyses = append(analyses, multicamAnalysis{
			Path:       renderPath,
			Source:     originalPath,
			TrackSlot:  part.TrackSlot,
			PartIndex:  part.PartIndex,
			SourceType: part.SourceType,
			Role:       part.Role,
			Metrics:    metrics,
			Envelope:   envelope,
			Meta:       meta,
		})
		defer cleanupRenderPath()
	}
	if len(analyses) == 0 {
		return multicamRenderResult{}, errors.New("no valid cameras to render")
	}

	masterDuration, err := a.probeDuration(stagedMasterAudioPath)
	if err != nil {
		return multicamRenderResult{}, err
	}
	totalSeconds := masterDuration
	if totalSeconds <= 0 {
		return multicamRenderResult{}, errors.New("master audio has invalid duration")
	}
	previewWindowStart, previewWindowEnd, previewBoundary, previewWarnings := resolveMulticamPreviewWindow(req, analyses, masterDuration)
	if previewWindowEnd <= previewWindowStart {
		previewWindowStart = 0
		previewWindowEnd = masterDuration
	}
	totalSeconds = previewWindowEnd

	editMode := strings.TrimSpace(strings.ToLower(req.EditMode))
	shots := []shotSegment(nil)
	speakerTimingWarnings := []string{}
	assemblyResult := assemblyTranscriptResult{}
	if editMode == "ai" || editMode == "smart-ai" {
		cacheConfig := defaultAssemblyTranscriptCacheConfig()
		cache, cachePath, cacheOK, _ := loadAssemblyTranscriptCache(req.MasterAudioPath, cacheConfig)
		if cacheOK {
			if send != nil {
				send(progressEvent{Message: "AssemblyAI: cached transcript found"})
				send(progressEvent{Message: "AssemblyAI: reused cached transcript"})
			}
			assemblyResult = assemblyTranscriptResult{
				Utterances:    cache.Utterances,
				AudioDuration: cache.AudioDuration,
				CachePath:     cachePath,
				CacheUsed:     true,
			}
			shots, speakerTimingWarnings = buildSpeakerShotPlanWithDiagnostics(analyses, assemblyResult.Utterances, totalSeconds, primaryIndex, minShot)
		} else {
			if strings.TrimSpace(req.AssemblyAIKey) == "" {
				return multicamRenderResult{}, errors.New("для умного AI multicam нужен ключ AssemblyAI")
			}
			if send != nil {
				send(progressEvent{Message: "AI: diarization и speaker-based shot plan..."})
			}
			assemblyResult, err = a.transcribeWithAssemblyAI(context.Background(), req.MasterAudioPath, req.AssemblyAIKey, send)
			if err != nil {
				return multicamRenderResult{}, err
			}
			shots, speakerTimingWarnings = buildSpeakerShotPlanWithDiagnostics(analyses, assemblyResult.Utterances, totalSeconds, primaryIndex, minShot)
		}
	}
	if len(shots) == 0 {
		shots = buildShotPlan(analyses, totalSeconds, shotWindow, minShot, primaryIndex)
	}
	if len(shots) == 0 {
		return multicamRenderResult{}, errors.New("failed to build shot plan")
	}
	if previewWindowStart > 0 || previewWindowEnd < masterDuration-0.001 {
		shots = trimShotSegmentsToMasterWindow(shots, previewWindowStart, previewWindowEnd)
		if len(shots) == 0 {
			return multicamRenderResult{}, errors.New("no multicam segments in requested preview window")
		}
	}
	shots, _, adjustedTotalSeconds := normalizeRenderableShots(analyses, shots, totalSeconds, primaryIndex)
	if len(shots) == 0 {
		return multicamRenderResult{}, errors.New("no renderable multicam segments after availability normalization")
	}
	totalSeconds = adjustedTotalSeconds
	compiledShots, compiledSegments, outputDuration, audioTrimStart, audioTrimEnd, timingWarnings := compileMulticamTiming(shots, analyses)
	timingWarnings = append(analysisTimingWarnings, timingWarnings...)
	timingWarnings = append(previewWarnings, timingWarnings...)
	timingWarnings = append(timingWarnings, multicamPartChainWarnings(analyses)...)
	timingWarnings = append(timingWarnings, assemblyResult.CacheWarnings...)
	timingWarnings = append(timingWarnings, speakerTimingWarnings...)
	if len(compiledSegments) == 0 {
		return multicamRenderResult{}, errors.New("no renderable multicam segments")
	}
	shots = compiledShots
	totalSeconds = outputDuration

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return multicamRenderResult{}, err
	}

	referenceMeta := analyses[primaryIndex].Meta
	if referenceMeta.Width <= 0 {
		referenceMeta.Width = 1920
	}
	if referenceMeta.Height <= 0 {
		referenceMeta.Height = 1080
	}
	if referenceMeta.FPS <= 0 {
		referenceMeta.FPS = 25
	}
	fpsValue := trimFloat(referenceMeta.FPS, 3)

	filterScriptPath, cleanupFilterScript, err := newMulticamFilterScriptPath(stagedOutputPath)
	if err != nil {
		return multicamRenderResult{}, err
	}
	defer cleanupFilterScript()
	assembly, err := buildMulticamFFmpegAssembly(analyses, compiledSegments, stagedMasterAudioPath, stagedOutputPath, filterScriptPath, referenceMeta, fpsValue, backend, crf, preset)
	if err != nil {
		return multicamRenderResult{}, err
	}
	if err := os.WriteFile(filterScriptPath, []byte(assembly.FilterGraph), 0600); err != nil {
		return multicamRenderResult{}, err
	}

	ffmpegArgs := assembly.Args
	args := append([]string{}, backend.PrefixArgs...)
	args = append(args, ffmpegArgs...)
	renderSegments := make([]multicamRenderSegmentSummary, 0, len(assembly.UsedSegments))
	for _, segment := range assembly.UsedSegments {
		renderSegments = append(renderSegments, segment.Summary)
	}
	result := multicamRenderResult{
		OutputPath:          outputPath,
		Command:             shellJoin(append([]string{backend.Executable}, args...)),
		Shots:               shots,
		RenderSegments:      renderSegments,
		TotalSeconds:        totalSeconds,
		AudioTrimStart:      audioTrimStart,
		AudioTrimEnd:        audioTrimEnd,
		PreviewMode:         strings.TrimSpace(strings.ToLower(req.PreviewMode)),
		PreviewWindowStart:  previewWindowStart,
		PreviewWindowEnd:    previewWindowEnd,
		PreviewBoundary:     previewBoundary,
		TimingWarnings:      timingWarnings,
		AssemblyAICachePath: assemblyResult.CachePath,
		AssemblyAICacheUsed: assemblyResult.CacheUsed,
		RenderTimingMode:    "filter-trim-precomputed-segments",
		RenderAssemblyMode:  "single-source-inputs-filter-script",
		UniqueVideoInputs:   assembly.UniqueVideoInputs,
		RenderSegmentCount:  len(assembly.UsedSegments),
		FilterGraph:         assembly.FilterGraph,
		RenderStatus:        "running",
	}
	planPath, err := writeMulticamRenderPlan(result)
	if err != nil {
		result.TimingWarnings = append(result.TimingWarnings, fmt.Sprintf("failed to write plan json: %v", err))
	} else {
		result.PlanPath = planPath
	}
	start := time.Now()
	if send != nil {
		send(progressEvent{Message: "ffmpeg: starting multicam render..."})
	}
	if err := a.runFFmpegCommand(backend.Executable, args, totalSeconds, send); err != nil {
		result.Elapsed = time.Since(start)
		result.RenderStatus = "failed"
		result.RenderError = err.Error()
		cleanupFailedMulticamOutput(outputPath)
		_, _ = writeMulticamRenderPlan(result)
		return result, err
	}
	if err := finalizeOutput(); err != nil {
		result.Elapsed = time.Since(start)
		result.RenderStatus = "failed"
		result.RenderError = err.Error()
		cleanupFailedMulticamOutput(outputPath)
		_, _ = writeMulticamRenderPlan(result)
		return result, err
	}
	result.Elapsed = time.Since(start)
	result.RenderStatus = "completed"
	result.RenderError = ""
	_, _ = writeMulticamRenderPlan(result)
	cleanupDirectoryIfEmpty(filepath.Join(filepath.Dir(outputPath), "aligned"))
	return result, nil
}

func buildMulticamVideoTransform(camera multicamAnalysis, referenceMeta videoStreamMeta, fpsValue string) string {
	if camera.SourceType == "horizontal-dual" && (camera.Role == "left-close" || camera.Role == "right-close") {
		if filter := buildHorizontalDualCloseFilter(camera.Meta, referenceMeta, camera.Role, fpsValue); filter != "" {
			return filter
		}
	}
	return fmt.Sprintf(
		"scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1,fps=%s",
		referenceMeta.Width,
		referenceMeta.Height,
		referenceMeta.Width,
		referenceMeta.Height,
		fpsValue,
	)
}

func buildMulticamFFmpegAssembly(analyses []multicamAnalysis, compiledSegments []compiledMulticamSegment, masterAudioPath, outputPath, filterScriptPath string, referenceMeta videoStreamMeta, fpsValue string, backend executionPlan, crf int, preset string) (multicamFFmpegAssembly, error) {
	usedSegments := make([]compiledMulticamSegment, 0, len(compiledSegments))
	videoInputs := []int{}
	videoInputByPath := map[string]int{}
	usageByInput := map[int]int{}
	for _, segment := range compiledSegments {
		if segment.CameraIndex < 0 || segment.CameraIndex >= len(analyses) {
			continue
		}
		summary := segment.Summary
		if summary.SourceStart < 0 || summary.SourceEnd <= summary.SourceStart || summary.MasterEnd <= summary.MasterStart {
			continue
		}
		camera := analyses[segment.CameraIndex]
		key := comparablePath(camera.Path)
		inputIndex, ok := videoInputByPath[key]
		if !ok {
			inputIndex = len(videoInputs)
			videoInputByPath[key] = inputIndex
			videoInputs = append(videoInputs, segment.CameraIndex)
		}
		usageByInput[inputIndex]++
		usedSegments = append(usedSegments, segment)
	}
	if len(usedSegments) == 0 {
		return multicamFFmpegAssembly{}, errors.New("no renderable multicam segments")
	}

	ffmpegArgs := []string{"-y", "-nostdin"}
	for _, cameraIndex := range videoInputs {
		ffmpegArgs = append(ffmpegArgs, "-i", analyses[cameraIndex].Path)
	}
	audioInputIndex := len(videoInputs)
	ffmpegArgs = append(ffmpegArgs, "-i", masterAudioPath)

	filterParts := make([]string, 0, len(videoInputs)+len(usedSegments)*2+2)
	videoSourceLabels := map[int][]string{}
	for inputIndex := range videoInputs {
		count := usageByInput[inputIndex]
		if count == 1 {
			videoSourceLabels[inputIndex] = []string{fmt.Sprintf("[%d:v]", inputIndex)}
			continue
		}
		labels := make([]string, 0, count)
		for branch := 0; branch < count; branch++ {
			labels = append(labels, fmt.Sprintf("[vsrc%d_%d]", inputIndex, branch))
		}
		filterParts = append(filterParts, fmt.Sprintf("[%d:v]split=%d%s", inputIndex, count, strings.Join(labels, "")))
		videoSourceLabels[inputIndex] = labels
	}

	audioSourceLabels := make([]string, len(usedSegments))
	if len(usedSegments) == 1 {
		audioSourceLabels[0] = fmt.Sprintf("[%d:a]", audioInputIndex)
	} else {
		for index := range usedSegments {
			audioSourceLabels[index] = fmt.Sprintf("[asrc%d]", index)
		}
		filterParts = append(filterParts, fmt.Sprintf("[%d:a]asplit=%d%s", audioInputIndex, len(usedSegments), strings.Join(audioSourceLabels, "")))
	}

	nextVideoBranch := map[int]int{}
	concatInputs := make([]string, 0, len(usedSegments))
	for segmentIndex, segment := range usedSegments {
		camera := analyses[segment.CameraIndex]
		inputIndex := videoInputByPath[comparablePath(camera.Path)]
		branch := nextVideoBranch[inputIndex]
		nextVideoBranch[inputIndex] = branch + 1
		sourceLabel := videoSourceLabels[inputIndex][branch]
		videoLabel := fmt.Sprintf("v%d", segmentIndex)
		audioLabel := fmt.Sprintf("a%d", segmentIndex)
		scalePart := buildMulticamVideoTransform(camera, referenceMeta, fpsValue)
		filterParts = append(filterParts, fmt.Sprintf(
			"%strim=start=%s:end=%s,%s,setpts=PTS-STARTPTS[%s]",
			sourceLabel,
			trimFloat(segment.Summary.SourceStart, 6),
			trimFloat(segment.Summary.SourceEnd, 6),
			scalePart,
			videoLabel,
		))
		filterParts = append(filterParts, fmt.Sprintf(
			"%satrim=start=%s:end=%s,asetpts=PTS-STARTPTS,aresample=async=1:first_pts=0[%s]",
			audioSourceLabels[segmentIndex],
			trimFloat(segment.Summary.MasterStart, 6),
			trimFloat(segment.Summary.MasterEnd, 6),
			audioLabel,
		))
		concatInputs = append(concatInputs, fmt.Sprintf("[%s][%s]", videoLabel, audioLabel))
	}
	filterParts = append(filterParts, fmt.Sprintf("%sconcat=n=%d:v=1:a=1[vout][aout]", strings.Join(concatInputs, ""), len(concatInputs)))

	ffmpegArgs = append(ffmpegArgs,
		"-filter_complex_script", filterScriptPath,
		"-map", "[vout]",
		"-map", "[aout]",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
	)
	ffmpegArgs = append(ffmpegArgs, videoEncodeArgsForMode(backend.Mode, crf, preset)...)
	ffmpegArgs = append(ffmpegArgs, "-progress", "pipe:1", "-nostats", outputPath)

	return multicamFFmpegAssembly{
		Args:              ffmpegArgs,
		FilterGraph:       strings.Join(filterParts, ";"),
		UsedSegments:      usedSegments,
		UniqueVideoInputs: len(videoInputs),
	}, nil
}

func newMulticamFilterScriptPath(stagedOutputPath string) (string, func(), error) {
	file, err := os.CreateTemp(filepath.Dir(stagedOutputPath), ".autosync-filter-*.txt")
	if err != nil {
		return "", nil, err
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	return path, func() { _ = os.Remove(path) }, nil
}

func buildHorizontalDualCloseFilter(sourceMeta, referenceMeta videoStreamMeta, role, fpsValue string) string {
	sourceWidth := sourceMeta.Width
	sourceHeight := sourceMeta.Height
	targetWidth := referenceMeta.Width
	targetHeight := referenceMeta.Height
	if sourceWidth <= 0 || sourceHeight <= 0 || targetWidth <= 0 || targetHeight <= 0 {
		return ""
	}
	cropHeight := sourceHeight
	cropWidth := int(math.Round(float64(cropHeight) * float64(targetWidth) / float64(targetHeight)))
	if cropWidth <= 0 || cropWidth > sourceWidth {
		cropWidth = sourceWidth
	}

	// Keep the speaker's back closer to the outer frame edge and move face room toward center.
	centerInset := int(math.Round(float64(sourceWidth) * 0.18))
	x := centerInset
	if role == "right-close" {
		x = sourceWidth - cropWidth - centerInset
	}
	if x < 0 {
		x = 0
	}
	if maxX := sourceWidth - cropWidth; x > maxX {
		x = maxX
	}

	return fmt.Sprintf(
		"crop=%d:%d:%d:0,scale=%d:%d:flags=lanczos,setsar=1,fps=%s",
		cropWidth,
		cropHeight,
		x,
		targetWidth,
		targetHeight,
		fpsValue,
	)
}

func (a *App) extractEnvelope(path string, duration float64) ([]float64, error) {
	if duration <= 0 {
		duration = defaultAnalyzeSeconds
	}
	samples, err := a.extractPCM(path, duration)
	if err != nil {
		return nil, err
	}
	env := buildEnvelope(samples, fineWindowSamples)
	if len(env) == 0 {
		return nil, errors.New("empty envelope")
	}
	normalizeInPlace(env)
	return env, nil
}

func buildShotPlan(cameras []multicamAnalysis, totalSeconds, shotWindow, minShot float64, primaryIndex int) []shotSegment {
	if totalSeconds <= 0 || len(cameras) == 0 {
		return nil
	}
	segments := make([]shotSegment, 0)
	switchThreshold := 0.12
	for start := 0.0; start < totalSeconds; start += shotWindow {
		end := math.Min(totalSeconds, start+shotWindow)
		bestIndex := -1
		bestScore := -math.MaxFloat64
		for index, camera := range cameras {
			if !cameraAvailableAt(camera, start, end) {
				continue
			}
			score := scoreCameraActivity(camera, start, end)
			if bestIndex == -1 || score > bestScore+0.03 || (math.Abs(score-bestScore) < 0.03 && index == primaryIndex) {
				bestIndex = index
				bestScore = score
			}
		}
		if bestIndex == -1 {
			bestIndex = selectBestTimelineCamera(cameras, start, end, primaryIndex, -1)
		}
		if len(segments) == 0 {
			segments = append(segments, shotSegment{CameraIndex: bestIndex, Start: start, End: end})
			continue
		}

		current := &segments[len(segments)-1]
		currentIndex := current.CameraIndex
		currentScore := -math.MaxFloat64
		if currentIndex >= 0 && currentIndex < len(cameras) && cameraAvailableAt(cameras[currentIndex], start, end) {
			currentScore = scoreCameraActivity(cameras[currentIndex], start, end)
		}

		chosenIndex := currentIndex
		currentDuration := current.End - current.Start
		if currentScore <= -math.MaxFloat64/2 {
			chosenIndex = bestIndex
		} else if bestIndex != currentIndex && currentDuration >= minShot && bestScore > currentScore+switchThreshold {
			chosenIndex = bestIndex
		}

		if chosenIndex == current.CameraIndex {
			current.End = end
		} else {
			segments = append(segments, shotSegment{CameraIndex: chosenIndex, Start: start, End: end})
		}
	}

	return smoothShotPlan(segments, minShot, primaryIndex)
}

func cameraAvailableAt(camera multicamAnalysis, start, end float64) bool {
	return cameraCoverage(camera, start, end) >= 0.98
}

func cameraCoverage(camera multicamAnalysis, start, end float64) float64 {
	if end <= start {
		return 0
	}
	alignedStart := camera.Metrics.DelaySeconds
	alignedEnd := camera.Metrics.DelaySeconds + camera.Meta.Duration
	overlapStart := math.Max(start, alignedStart)
	overlapEnd := math.Min(end, alignedEnd)
	if overlapEnd <= overlapStart {
		return 0
	}
	return (overlapEnd - overlapStart) / (end - start)
}

func scoreCameraActivity(camera multicamAnalysis, start, end float64) float64 {
	stepSeconds := float64(fineWindowSamples) / float64(defaultSampleRate)
	sourceStart := start - camera.Metrics.DelaySeconds
	sourceEnd := end - camera.Metrics.DelaySeconds
	if sourceEnd <= 0 || sourceStart >= camera.Meta.Duration {
		return -math.MaxFloat64
	}
	if sourceStart < 0 {
		sourceStart = 0
	}
	if sourceEnd > camera.Meta.Duration {
		sourceEnd = camera.Meta.Duration
	}
	startIndex := int(math.Floor(sourceStart / stepSeconds))
	endIndex := int(math.Ceil(sourceEnd / stepSeconds))
	if startIndex < 0 {
		startIndex = 0
	}
	if endIndex > len(camera.Envelope) {
		endIndex = len(camera.Envelope)
	}
	if endIndex-startIndex <= 0 {
		return -math.MaxFloat64
	}

	var sum float64
	for _, value := range camera.Envelope[startIndex:endIndex] {
		sum += math.Abs(value)
	}
	return sum / float64(endIndex-startIndex)
}

func smoothShotPlan(segments []shotSegment, minShot float64, primaryIndex int) []shotSegment {
	if len(segments) == 0 {
		return nil
	}
	for i := 1; i < len(segments)-1; i++ {
		if segments[i].End-segments[i].Start >= minShot {
			continue
		}
		if segments[i-1].CameraIndex == segments[i+1].CameraIndex {
			segments[i-1].End = segments[i+1].End
			segments = append(segments[:i], segments[i+1:]...)
			i--
			continue
		}
		if segments[i-1].End-segments[i-1].Start >= segments[i+1].End-segments[i+1].Start {
			segments[i-1].End = segments[i].End
			segments = append(segments[:i], segments[i+1:]...)
		} else {
			segments[i+1].Start = segments[i].Start
			segments = append(segments[:i], segments[i+1:]...)
		}
		i--
	}
	if len(segments) > 0 && segments[0].End-segments[0].Start < minShot {
		segments[0].CameraIndex = primaryIndex
	}
	merged := make([]shotSegment, 0, len(segments))
	for _, segment := range segments {
		if len(merged) > 0 && merged[len(merged)-1].CameraIndex == segment.CameraIndex {
			merged[len(merged)-1].End = segment.End
			continue
		}
		merged = append(merged, segment)
	}
	return merged
}

func normalizeRenderableShot(camera multicamAnalysis, shot shotSegment) (shotSegment, bool) {
	start := math.Max(shot.Start, camera.Metrics.DelaySeconds)
	end := math.Min(shot.End, camera.Metrics.DelaySeconds+camera.Meta.Duration)
	if end <= start {
		return shotSegment{}, false
	}
	shot.Start = start
	shot.End = end
	return shot, true
}

func normalizeRenderableShots(cameras []multicamAnalysis, shots []shotSegment, totalSeconds float64, primaryIndex int) ([]shotSegment, float64, float64) {
	if len(shots) == 0 {
		return nil, 0, totalSeconds
	}

	normalized := make([]shotSegment, 0, len(shots))
	for _, shot := range shots {
		if shot.CameraIndex >= 0 && shot.CameraIndex < len(cameras) {
			if adjusted, ok := normalizeRenderableShot(cameras[shot.CameraIndex], shot); ok {
				normalized = append(normalized, adjusted)
				continue
			}
		}

		alternate := selectBestTimelineCamera(cameras, shot.Start, shot.End, primaryIndex, shot.CameraIndex)
		if alternate >= 0 && alternate < len(cameras) {
			if adjusted, ok := normalizeRenderableShot(cameras[alternate], shotSegment{CameraIndex: alternate, Start: shot.Start, End: shot.End}); ok {
				normalized = append(normalized, adjusted)
			}
		}
	}
	if len(normalized) == 0 {
		return nil, 0, totalSeconds
	}

	filled := make([]shotSegment, 0, len(normalized)*2)
	filled = append(filled, normalized[0])
	for _, segment := range normalized[1:] {
		last := &filled[len(filled)-1]
		if segment.Start > last.End {
			gapStart := last.End
			gapEnd := segment.Start

			if extended, ok := normalizeRenderableShot(cameras[last.CameraIndex], shotSegment{CameraIndex: last.CameraIndex, Start: gapStart, End: gapEnd}); ok && math.Abs(extended.Start-gapStart) < 0.001 {
				last.End = extended.End
			} else if extended, ok := normalizeRenderableShot(cameras[segment.CameraIndex], shotSegment{CameraIndex: segment.CameraIndex, Start: gapStart, End: gapEnd}); ok && math.Abs(extended.End-gapEnd) < 0.001 {
				segment.Start = extended.Start
			} else {
				gapCamera := selectBestTimelineCamera(cameras, gapStart, gapEnd, last.CameraIndex, -1)
				if gapCamera >= 0 && gapCamera < len(cameras) {
					if gap, ok := normalizeRenderableShot(cameras[gapCamera], shotSegment{CameraIndex: gapCamera, Start: gapStart, End: gapEnd}); ok {
						if len(filled) > 0 && filled[len(filled)-1].CameraIndex == gap.CameraIndex && gap.Start <= filled[len(filled)-1].End+0.001 {
							if gap.End > filled[len(filled)-1].End {
								filled[len(filled)-1].End = gap.End
							}
						} else {
							filled = append(filled, gap)
						}
					}
				}
			}
		}

		if len(filled) > 0 && filled[len(filled)-1].CameraIndex == segment.CameraIndex && segment.Start <= filled[len(filled)-1].End+0.001 {
			if segment.End > filled[len(filled)-1].End {
				filled[len(filled)-1].End = segment.End
			}
			continue
		}
		filled = append(filled, segment)
	}

	trimStart := math.Max(0, filled[0].Start)
	for i := range filled {
		filled[i].MasterStart = filled[i].Start
		filled[i].MasterEnd = filled[i].End
	}
	if trimStart > 0 {
		for i := range filled {
			filled[i].Start -= trimStart
			filled[i].End -= trimStart
		}
		totalSeconds -= trimStart
	}
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	return filled, trimStart, totalSeconds
}

func buildSpeakerShotPlan(cameras []multicamAnalysis, utterances []AssemblyUtterance, totalSeconds float64, primaryIndex int, minShot float64) []shotSegment {
	shots, _ := buildSpeakerShotPlanWithDiagnostics(cameras, utterances, totalSeconds, primaryIndex, minShot)
	return shots
}

func buildSpeakerShotPlanWithDiagnostics(cameras []multicamAnalysis, utterances []AssemblyUtterance, totalSeconds float64, primaryIndex int, minShot float64) ([]shotSegment, []string) {
	cameraCount := len(cameras)
	if totalSeconds <= 0 || cameraCount <= 0 {
		return nil, nil
	}
	speakerTrackMap, diagnostics := buildSpeakerTrackMap(cameras, utterances, primaryIndex, minShot)

	segments := make([]shotSegment, 0, len(utterances)+2)
	cursor := 0.0
	for _, utterance := range utterances {
		start := math.Max(0, float64(utterance.Start)/1000.0)
		end := math.Min(totalSeconds, float64(utterance.End)/1000.0)
		if end <= start {
			continue
		}
		if start > cursor {
			gapCamera := selectBestTimelineCamera(cameras, cursor, start, primaryIndex, -1)
			segments = append(segments, shotSegment{CameraIndex: gapCamera, Start: cursor, End: start})
		}
		if slot, ok := speakerTrackMap[strings.TrimSpace(utterance.Speaker)]; ok {
			segments = append(segments, segmentsForMappedTrack(cameras, slot, start, end, primaryIndex)...)
		} else {
			cam := selectBestTimelineCamera(cameras, start, end, primaryIndex, -1)
			segments = append(segments, shotSegment{CameraIndex: cam, Start: start, End: end})
		}
		cursor = end
	}
	if cursor < totalSeconds {
		tailCamera := selectBestTimelineCamera(cameras, cursor, totalSeconds, primaryIndex, -1)
		segments = append(segments, shotSegment{CameraIndex: tailCamera, Start: cursor, End: totalSeconds})
	}

	merged := make([]shotSegment, 0, len(segments))
	for _, segment := range segments {
		if len(merged) > 0 && merged[len(merged)-1].CameraIndex == segment.CameraIndex {
			merged[len(merged)-1].End = segment.End
			continue
		}
		merged = append(merged, segment)
	}
	return diversifyPrimaryShots(cameras, smoothShotPlan(merged, minShot, primaryIndex), primaryIndex, minShot), diagnostics
}

func buildSpeakerTrackMap(cameras []multicamAnalysis, utterances []AssemblyUtterance, primaryIndex int, minShot float64) (map[string]int, []string) {
	slots := baseSpeakerTrackSlots(cameras, primaryIndex)
	if len(slots) == 0 {
		return nil, nil
	}
	durationBySpeaker := map[string]float64{}
	for _, utterance := range utterances {
		speaker := strings.TrimSpace(utterance.Speaker)
		if speaker == "" {
			continue
		}
		durationBySpeaker[speaker] += math.Max(0, float64(utterance.End-utterance.Start)/1000.0)
	}
	speakers := make([]string, 0, len(durationBySpeaker))
	for speaker := range durationBySpeaker {
		speakers = append(speakers, speaker)
	}
	sort.Slice(speakers, func(i, j int) bool {
		if math.Abs(durationBySpeaker[speakers[i]]-durationBySpeaker[speakers[j]]) > 0.001 {
			return durationBySpeaker[speakers[i]] > durationBySpeaker[speakers[j]]
		}
		return speakers[i] < speakers[j]
	})
	if len(speakers) == 0 {
		return nil, nil
	}
	if len(speakers) > 2 {
		speakers = speakers[:2]
	}
	mapping := map[string]int{speakers[0]: slots[0]}
	if len(speakers) == 1 || len(slots) == 1 {
		return mapping, []string{fmt.Sprintf("Smart AI speaker mapping: %s -> Cam %d", speakers[0], slots[0])}
	}

	minEvidenceDuration := math.Max(minShot, 2.0)
	score := func(speaker string, slot int) float64 {
		var sum float64
		for _, utterance := range utterances {
			if strings.TrimSpace(utterance.Speaker) != speaker {
				continue
			}
			start := float64(utterance.Start) / 1000.0
			end := float64(utterance.End) / 1000.0
			duration := end - start
			if duration < minEvidenceDuration {
				continue
			}
			cameraIndex := selectCameraForTrack(cameras, slot, start, end)
			if cameraIndex < 0 {
				continue
			}
			activity := scoreCameraActivity(cameras[cameraIndex], start, end)
			if activity <= -math.MaxFloat64/2 {
				continue
			}
			sum += activity * duration
		}
		return sum
	}
	direct := score(speakers[0], slots[0]) + score(speakers[1], slots[1])
	swapped := score(speakers[0], slots[1]) + score(speakers[1], slots[0])
	if swapped > direct+0.001 {
		mapping[speakers[0]] = slots[1]
		mapping[speakers[1]] = slots[0]
	} else {
		mapping[speakers[1]] = slots[1]
	}
	return mapping, []string{fmt.Sprintf(
		"Smart AI speaker mapping: %s -> Cam %d, %s -> Cam %d (aggregate activity %.3f vs %.3f)",
		speakers[0], mapping[speakers[0]], speakers[1], mapping[speakers[1]], direct, swapped,
	)}
}

func baseSpeakerTrackSlots(cameras []multicamAnalysis, primaryIndex int) []int {
	primarySlot := 1
	if primaryIndex >= 0 && primaryIndex < len(cameras) && cameras[primaryIndex].TrackSlot > 0 {
		primarySlot = cameras[primaryIndex].TrackSlot
	}
	found := map[int]bool{}
	for _, camera := range cameras {
		if camera.TrackSlot <= 0 || camera.TrackSlot > 2 || normalizeMulticamSourceType(camera.SourceType, camera.TrackSlot) != "standard" {
			continue
		}
		found[camera.TrackSlot] = true
	}
	slots := []int{}
	if found[primarySlot] {
		slots = append(slots, primarySlot)
		delete(found, primarySlot)
	}
	for slot := 1; slot <= 2; slot++ {
		if found[slot] {
			slots = append(slots, slot)
		}
	}
	return slots
}

func selectCameraForTrack(cameras []multicamAnalysis, trackSlot int, start, end float64) int {
	bestIndex := -1
	bestCoverage := 0.0
	for index, camera := range cameras {
		if camera.TrackSlot != trackSlot {
			continue
		}
		coverage := cameraCoverage(camera, start, end)
		if coverage > bestCoverage+0.001 {
			bestIndex = index
			bestCoverage = coverage
		}
	}
	if bestCoverage >= 0.85 {
		return bestIndex
	}
	return -1
}

func segmentsForMappedTrack(cameras []multicamAnalysis, trackSlot int, start, end float64, fallbackIndex int) []shotSegment {
	segments := []shotSegment{}
	cursor := start
	for cursor < end-0.001 {
		bestIndex := -1
		bestEnd := cursor
		nextTrackStart := end
		for index, camera := range cameras {
			if camera.TrackSlot != trackSlot {
				continue
			}
			coverageStart := camera.Metrics.DelaySeconds
			coverageEnd := camera.Metrics.DelaySeconds + camera.Meta.Duration
			if coverageStart > cursor+0.001 && coverageStart < nextTrackStart {
				nextTrackStart = coverageStart
			}
			if coverageStart <= cursor+0.001 && coverageEnd > cursor+0.001 && coverageEnd > bestEnd {
				bestIndex = index
				bestEnd = coverageEnd
			}
		}
		if bestIndex >= 0 {
			segmentEnd := math.Min(end, bestEnd)
			segments = append(segments, shotSegment{CameraIndex: bestIndex, Start: cursor, End: segmentEnd})
			cursor = segmentEnd
			continue
		}
		gapEnd := math.Min(end, nextTrackStart)
		if gapEnd <= cursor+0.001 {
			gapEnd = end
		}
		alternate := selectBestTimelineCamera(cameras, cursor, gapEnd, fallbackIndex, -1)
		segments = append(segments, shotSegment{CameraIndex: alternate, Start: cursor, End: gapEnd})
		cursor = gapEnd
	}
	return segments
}

func selectBestTimelineCamera(cameras []multicamAnalysis, start, end float64, preferredIndex, avoidIndex int) int {
	bestIndex := -1
	bestScore := -math.MaxFloat64
	for idx, camera := range cameras {
		if idx == avoidIndex {
			continue
		}
		coverage := cameraCoverage(camera, start, end)
		if coverage < 0.85 {
			continue
		}
		score := scoreCameraActivity(camera, start, end)
		if bestIndex == -1 || score > bestScore+0.02 || (math.Abs(score-bestScore) < 0.02 && idx == preferredIndex) {
			bestIndex = idx
			bestScore = score
		}
	}
	if bestIndex != -1 {
		return bestIndex
	}

	bestCoverage := -1.0
	for idx, camera := range cameras {
		if idx == avoidIndex {
			continue
		}
		coverage := cameraCoverage(camera, start, end)
		if coverage <= 0 {
			continue
		}
		score := scoreCameraActivity(camera, start, end)
		if coverage > bestCoverage+0.05 || (math.Abs(coverage-bestCoverage) < 0.05 && (bestIndex == -1 || score > bestScore+0.02 || (math.Abs(score-bestScore) < 0.02 && idx == preferredIndex))) {
			bestIndex = idx
			bestCoverage = coverage
			bestScore = score
		}
	}
	if bestIndex != -1 {
		return bestIndex
	}
	if preferredIndex >= 0 && preferredIndex < len(cameras) {
		return preferredIndex
	}
	return 0
}

func diversifyPrimaryShots(cameras []multicamAnalysis, segments []shotSegment, primaryIndex int, minShot float64) []shotSegment {
	if distinctMulticamTrackCount(cameras) < 3 || len(segments) == 0 {
		return segments
	}

	minCutaway := math.Max(minShot, 3.0)
	longSegmentThreshold := math.Max(minShot*3, 14.0)
	diversified := make([]shotSegment, 0, len(segments)+len(segments)/2)
	primaryTrackSlot := 0
	if primaryIndex >= 0 && primaryIndex < len(cameras) {
		primaryTrackSlot = cameras[primaryIndex].TrackSlot
	}

	for i, segment := range segments {
		duration := segment.End - segment.Start
		if segment.CameraIndex < 0 || segment.CameraIndex >= len(cameras) || cameras[segment.CameraIndex].TrackSlot != primaryTrackSlot || duration < longSegmentThreshold {
			diversified = append(diversified, segment)
			continue
		}

		avoidIndex := -1
		if len(diversified) > 0 {
			avoidIndex = diversified[len(diversified)-1].CameraIndex
		}
		if i+1 < len(segments) && (segments[i+1].CameraIndex < 0 || segments[i+1].CameraIndex >= len(cameras) || cameras[segments[i+1].CameraIndex].TrackSlot != primaryTrackSlot) {
			avoidIndex = segments[i+1].CameraIndex
		}

		cutawayDuration := math.Min(math.Max(duration/3.0, minCutaway), duration-minCutaway)
		if cutawayDuration < minCutaway {
			diversified = append(diversified, segment)
			continue
		}

		cutawayStart := segment.Start + (duration-cutawayDuration)/2.0
		cutawayEnd := cutawayStart + cutawayDuration
		alternateIndex := selectBestTimelineCamera(cameras, cutawayStart, cutawayEnd, segment.CameraIndex, avoidIndex)
		if alternateIndex == segment.CameraIndex {
			diversified = append(diversified, segment)
			continue
		}

		if cutawayStart-segment.Start >= minShot {
			diversified = append(diversified, shotSegment{CameraIndex: segment.CameraIndex, Start: segment.Start, End: cutawayStart})
		}
		diversified = append(diversified, shotSegment{CameraIndex: alternateIndex, Start: cutawayStart, End: cutawayEnd})
		if segment.End-cutawayEnd >= minShot {
			diversified = append(diversified, shotSegment{CameraIndex: segment.CameraIndex, Start: cutawayEnd, End: segment.End})
		}
	}

	return smoothShotPlan(diversified, minShot, primaryIndex)
}

func distinctMulticamTrackCount(cameras []multicamAnalysis) int {
	slots := map[int]bool{}
	for index, camera := range cameras {
		slot := camera.TrackSlot
		if slot <= 0 {
			slot = index + 1
		}
		slots[slot] = true
	}
	return len(slots)
}

func (a *App) renderSyncedFile(req syncRenderRequest, send func(progressEvent)) (string, string, time.Duration, error) {
	crf := req.CRF
	if crf <= 0 {
		crf = 18
	}
	preset := strings.TrimSpace(req.Preset)
	if preset == "" {
		preset = "medium"
	}
	outputPath := resolveSyncOutputPath(req.VideoPath, req.OutputPath)
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return "", "", 0, err
	}
	stagingRoot := ensureOutputStagingRoot(filepath.Dir(outputPath))
	stagedVideoPath, cleanupVideo, err := stageInputPathForWindowsInDir(req.VideoPath, stagingRoot)
	if err != nil {
		return "", "", 0, err
	}
	defer cleanupVideo()

	stagedAudioPath, cleanupAudio, err := stageInputPathForWindowsInDir(req.AudioPath, stagingRoot)
	if err != nil {
		return "", "", 0, err
	}
	defer cleanupAudio()

	stagedOutputPath, finalizeOutput, cleanupOutput, err := stageOutputPathForWindows(outputPath, stagingRoot)
	if err != nil {
		return "", "", 0, err
	}
	defer cleanupOutput()

	backend, err := a.resolveExecutionPlan(req.ExecutionMode, req.RemoteAddress, req.RemoteSecret, req.RemoteClientPath, true)
	if err != nil {
		return "", "", 0, err
	}
	if backend.Cleanup != nil {
		defer backend.Cleanup()
	}

	delay := req.DelaySeconds
	var filter string
	if delay >= 0 {
		filter = fmt.Sprintf("[0:v]setpts=PTS-STARTPTS[v];[1:a]atrim=start=%.6f,asetpts=PTS-STARTPTS,aresample=async=1:first_pts=0[a]", delay)
	} else {
		filter = fmt.Sprintf("[0:v]trim=start=%.6f,setpts=PTS-STARTPTS[v];[1:a]asetpts=PTS-STARTPTS,aresample=async=1:first_pts=0[a]", math.Abs(delay))
	}
	totalSeconds := 0.0
	videoDuration, videoErr := a.probeDuration(stagedVideoPath)
	audioDuration, audioErr := a.probeDuration(stagedAudioPath)
	if videoErr == nil && audioErr == nil {
		totalSeconds = math.Min(videoDuration, audioDuration)
	}
	if req.PreviewSeconds > 0 && (totalSeconds == 0 || req.PreviewSeconds < totalSeconds) {
		totalSeconds = req.PreviewSeconds
	}

	ffmpegArgs := []string{
		"-y",
		"-i", stagedVideoPath,
		"-i", stagedAudioPath,
		"-filter_complex", filter,
		"-map", "[v]",
		"-map", "[a]",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
		"-shortest",
	}
	ffmpegArgs = append(ffmpegArgs, videoEncodeArgsForMode(backend.Mode, crf, preset)...)
	if totalSeconds > 0 {
		ffmpegArgs = append(ffmpegArgs, "-t", trimFloat(totalSeconds, 3))
	}
	ffmpegArgs = append(ffmpegArgs, "-progress", "pipe:1", "-nostats", stagedOutputPath)
	args := append([]string{}, backend.PrefixArgs...)
	args = append(args, ffmpegArgs...)
	start := time.Now()
	if send != nil {
		send(progressEvent{Message: "ffmpeg: starting render..."})
	}
	if err := a.runFFmpegCommand(backend.Executable, args, totalSeconds, send); err != nil {
		return "", "", 0, err
	}
	if err := finalizeOutput(); err != nil {
		return "", "", 0, err
	}
	return outputPath, shellJoin(append([]string{backend.Executable}, args...)), time.Since(start), nil
}

func defaultAssemblyTranscriptCacheConfig() assemblyTranscriptCacheConfig {
	return assemblyTranscriptCacheConfig{
		SpeakerLabels:     true,
		SpeechModels:      []string{"universal-3-pro", "universal-2"},
		LanguageDetection: true,
	}
}

func assemblyTranscriptCachePath(audioPath string) string {
	dir := filepath.Dir(audioPath)
	base := strings.TrimSuffix(filepath.Base(audioPath), filepath.Ext(audioPath))
	base = strings.TrimSpace(base)
	if base == "" || base == "." {
		base = "master_audio"
	}
	return filepath.Join(dir, base+"_assemblyai.json")
}

func sourceModifiedAtForCache(info os.FileInfo) string {
	return info.ModTime().UTC().Format(time.RFC3339Nano)
}

func sameAssemblyConfig(a, b assemblyTranscriptCacheConfig) bool {
	if a.SpeakerLabels != b.SpeakerLabels || a.LanguageDetection != b.LanguageDetection {
		return false
	}
	if len(a.SpeechModels) != len(b.SpeechModels) {
		return false
	}
	for i := range a.SpeechModels {
		if strings.TrimSpace(a.SpeechModels[i]) != strings.TrimSpace(b.SpeechModels[i]) {
			return false
		}
	}
	return true
}

func loadAssemblyTranscriptCache(audioPath string, config assemblyTranscriptCacheConfig) (assemblyTranscriptCache, string, bool, string) {
	cachePath := assemblyTranscriptCachePath(audioPath)
	info, err := os.Stat(audioPath)
	if err != nil {
		return assemblyTranscriptCache{}, cachePath, false, fmt.Sprintf("audio stat failed: %v", err)
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return assemblyTranscriptCache{}, cachePath, false, "cache missing"
		}
		return assemblyTranscriptCache{}, cachePath, false, fmt.Sprintf("cache unreadable: %v", err)
	}
	var cache assemblyTranscriptCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return assemblyTranscriptCache{}, cachePath, false, fmt.Sprintf("cache invalid json: %v", err)
	}
	if cache.Version != 1 {
		return assemblyTranscriptCache{}, cachePath, false, "cache version changed"
	}
	if comparablePath(cache.SourceAudioPath) != comparablePath(audioPath) {
		return assemblyTranscriptCache{}, cachePath, false, "source path changed"
	}
	if cache.SourceSize != info.Size() {
		return assemblyTranscriptCache{}, cachePath, false, "source size changed"
	}
	if strings.TrimSpace(cache.SourceModifiedAt) != sourceModifiedAtForCache(info) {
		return assemblyTranscriptCache{}, cachePath, false, "source modified time changed"
	}
	if !sameAssemblyConfig(cache.AssemblyConfig, config) {
		return assemblyTranscriptCache{}, cachePath, false, "AssemblyAI config changed"
	}
	if len(cache.Utterances) == 0 {
		return assemblyTranscriptCache{}, cachePath, false, "cache has no utterances"
	}
	return cache, cachePath, true, ""
}

func saveAssemblyTranscriptCache(audioPath string, config assemblyTranscriptCacheConfig, audioDuration float64, utterances []AssemblyUtterance) (string, error) {
	cachePath := assemblyTranscriptCachePath(audioPath)
	info, err := os.Stat(audioPath)
	if err != nil {
		return cachePath, err
	}
	payload := assemblyTranscriptCache{
		Version:          1,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		SourceAudioPath:  audioPath,
		SourceSize:       info.Size(),
		SourceModifiedAt: sourceModifiedAtForCache(info),
		AssemblyConfig:   config,
		AudioDuration:    audioDuration,
		Utterances:       utterances,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return cachePath, err
	}
	if err := os.WriteFile(cachePath, data, 0644); err != nil {
		return cachePath, err
	}
	return cachePath, nil
}

func (a *App) transcribeWithAssemblyAI(ctx context.Context, audioPath, apiKey string, send func(progressEvent)) (assemblyTranscriptResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	config := defaultAssemblyTranscriptCacheConfig()
	cache, cachePath, cacheOK, cacheReason := loadAssemblyTranscriptCache(audioPath, config)
	if cacheOK {
		if send != nil {
			send(progressEvent{Message: "AssemblyAI: cached transcript found"})
			send(progressEvent{Message: "AssemblyAI: reused cached transcript"})
		}
		return assemblyTranscriptResult{
			Utterances:    cache.Utterances,
			AudioDuration: cache.AudioDuration,
			CachePath:     cachePath,
			CacheUsed:     true,
		}, nil
	}
	if send != nil {
		send(progressEvent{Message: fmt.Sprintf("AssemblyAI: cache missing/stale, uploading audio (%s)", cacheReason)})
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return assemblyTranscriptResult{CachePath: cachePath}, errors.New("AssemblyAI key is required")
	}

	tempRoot := filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime", "analysis-temp")
	_ = os.MkdirAll(tempRoot, 0755)
	stagedAudioPath, cleanupAudio, err := stageInputPathForWindowsInDir(audioPath, tempRoot)
	if err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}
	defer cleanupAudio()
	tempWav := filepath.Join(tempRoot, fmt.Sprintf("ai_master_%d.wav", time.Now().UnixNano()))
	defer os.Remove(tempWav)

	cmd := newCommand(a.ffmpegPath, "-y", "-i", stagedAudioPath, "-vn", "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", tempWav)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return assemblyTranscriptResult{CachePath: cachePath}, fmt.Errorf("prepare wav: %s", msg)
	}
	if send != nil {
		send(progressEvent{Message: "AI: upload audio to AssemblyAI..."})
	}
	uploadURL, err := uploadAssemblyAIFile(ctx, apiKey, tempWav, send)
	if err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}

	body := fmt.Sprintf(`{"audio_url":"%s","speaker_labels":true,"speech_models":["universal-3-pro","universal-2"],"language_detection":true}`, uploadURL)
	req2, err := http.NewRequestWithContext(ctx, "POST", "https://api.assemblyai.com/v2/transcript", strings.NewReader(body))
	if err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}
	req2.Header.Set("Authorization", apiKey)
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := (&http.Client{Timeout: 10 * time.Minute}).Do(req2)
	if err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}
	defer resp2.Body.Close()
	transcriptBody, err := io.ReadAll(resp2.Body)
	if err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}
	var trRes AssemblyTranscriptRes
	if err := json.Unmarshal(transcriptBody, &trRes); err != nil {
		return assemblyTranscriptResult{CachePath: cachePath}, err
	}
	if resp2.StatusCode < 200 || resp2.StatusCode >= 300 {
		message := strings.TrimSpace(trRes.Error)
		if message == "" {
			message = strings.TrimSpace(string(transcriptBody))
		}
		if message == "" {
			message = resp2.Status
		}
		return assemblyTranscriptResult{CachePath: cachePath}, fmt.Errorf("AssemblyAI transcript start failed: %s", message)
	}
	if strings.TrimSpace(trRes.ID) == "" {
		if strings.TrimSpace(trRes.Error) != "" {
			return assemblyTranscriptResult{CachePath: cachePath}, fmt.Errorf("AssemblyAI transcript start failed: %s", strings.TrimSpace(trRes.Error))
		}
		return assemblyTranscriptResult{CachePath: cachePath}, fmt.Errorf("AssemblyAI transcript start failed: %s", strings.TrimSpace(string(transcriptBody)))
	}

	started := time.Now()
	audioDuration := trRes.AudioDuration
	for {
		if err := ctx.Err(); err != nil {
			return assemblyTranscriptResult{CachePath: cachePath}, errors.New("operation cancelled")
		}
		if send != nil {
			percent, message := estimateAssemblyAIProgress("queued", audioDuration, started)
			send(progressEvent{Percent: percent, Message: message})
		}
		select {
		case <-ctx.Done():
			return assemblyTranscriptResult{CachePath: cachePath}, errors.New("operation cancelled")
		case <-time.After(3 * time.Second):
		}

		pollReq, err := http.NewRequestWithContext(ctx, "GET", "https://api.assemblyai.com/v2/transcript/"+trRes.ID, nil)
		if err != nil {
			return assemblyTranscriptResult{CachePath: cachePath}, err
		}
		pollReq.Header.Set("Authorization", apiKey)
		pollResp, err := (&http.Client{Timeout: 2 * time.Minute}).Do(pollReq)
		if err != nil {
			return assemblyTranscriptResult{CachePath: cachePath}, err
		}
		var pollRes AssemblyPollRes
		err = json.NewDecoder(pollResp.Body).Decode(&pollRes)
		pollResp.Body.Close()
		if err != nil {
			return assemblyTranscriptResult{CachePath: cachePath}, err
		}
		if pollRes.AudioDuration > 0 {
			audioDuration = pollRes.AudioDuration
		}
		if send != nil {
			percent, message := estimateAssemblyAIProgress(pollRes.Status, audioDuration, started)
			send(progressEvent{Percent: percent, Message: message})
		}
		switch pollRes.Status {
		case "completed":
			result := assemblyTranscriptResult{
				Utterances:    pollRes.Utterances,
				AudioDuration: audioDuration,
				CachePath:     cachePath,
			}
			if len(pollRes.Utterances) > 0 {
				savedPath, err := saveAssemblyTranscriptCache(audioPath, config, audioDuration, pollRes.Utterances)
				result.CachePath = savedPath
				if err != nil {
					warning := fmt.Sprintf("AssemblyAI cache save failed: %v", err)
					result.CacheWarnings = append(result.CacheWarnings, warning)
					if send != nil {
						send(progressEvent{Message: warning})
					}
				} else if send != nil {
					send(progressEvent{Message: "AssemblyAI: transcript cache saved: " + savedPath})
				}
			}
			return result, nil
		case "error":
			if pollRes.Error == "" {
				pollRes.Error = "AssemblyAI transcription failed"
			}
			return assemblyTranscriptResult{CachePath: cachePath}, errors.New(pollRes.Error)
		}
	}
}

func uploadAssemblyAIFile(ctx context.Context, apiKey, path string, send func(progressEvent)) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 30 * time.Minute}
	const maxAttempts = 3

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", errors.New("operation cancelled")
		}
		if send != nil && attempt > 1 {
			send(progressEvent{Message: fmt.Sprintf("AI: retrying AssemblyAI upload (%d/%d)...", attempt, maxAttempts)})
		}

		file, err := os.Open(path)
		if err != nil {
			return "", err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", "https://api.assemblyai.com/v2/upload", file)
		if err != nil {
			file.Close()
			return "", err
		}
		req.Header.Set("Authorization", apiKey)
		req.Header.Set("Content-Type", "application/octet-stream")
		req.ContentLength = info.Size()

		resp, err := client.Do(req)
		file.Close()
		if err != nil {
			if attempt < maxAttempts && isRetryableAssemblyAIError(err) {
				time.Sleep(time.Duration(attempt*2) * time.Second)
				continue
			}
			return "", err
		}

		uploadBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			if attempt < maxAttempts && isRetryableAssemblyAIError(readErr) {
				time.Sleep(time.Duration(attempt*2) * time.Second)
				continue
			}
			return "", readErr
		}

		var upRes AssemblyUploadRes
		if err := json.Unmarshal(uploadBody, &upRes); err != nil {
			return "", err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			message := strings.TrimSpace(upRes.Error)
			if message == "" {
				message = strings.TrimSpace(string(uploadBody))
			}
			if message == "" {
				message = resp.Status
			}
			return "", fmt.Errorf("AssemblyAI upload failed: %s", message)
		}
		if strings.TrimSpace(upRes.UploadURL) == "" {
			if strings.TrimSpace(upRes.Error) != "" {
				return "", fmt.Errorf("AssemblyAI upload failed: %s", strings.TrimSpace(upRes.Error))
			}
			return "", errors.New("AssemblyAI upload failed")
		}
		return strings.TrimSpace(upRes.UploadURL), nil
	}

	return "", errors.New("AssemblyAI upload failed")
}

func isRetryableAssemblyAIError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}
	message := strings.ToLower(strings.TrimSpace(err.Error()))
	return strings.Contains(message, "eof") ||
		strings.Contains(message, "connection reset") ||
		strings.Contains(message, "connection aborted") ||
		strings.Contains(message, "forcibly closed") ||
		strings.Contains(message, "remote host") ||
		strings.Contains(message, "wsarecv") ||
		strings.Contains(message, "unexpected eof") ||
		strings.Contains(message, "broken pipe")
}

func estimateAssemblyAIProgress(status string, audioDuration float64, started time.Time) (float64, string) {
	status = strings.TrimSpace(strings.ToLower(status))
	elapsed := time.Since(started).Seconds()
	if elapsed < 0 {
		elapsed = 0
	}
	switch status {
	case "completed":
		return 100, "AssemblyAI: completed"
	case "error":
		return 0, "AssemblyAI: failed"
	case "processing":
		if audioDuration > 0 {
			ratioBase := math.Max(audioDuration*0.85, 20)
			estimate := 32 + (elapsed/ratioBase)*58
			if estimate > 94 {
				estimate = 94
			}
			return round(estimate, 1), fmt.Sprintf("AssemblyAI: processing (~%.1f%% estimate)", round(estimate, 1))
		}
		return 55, fmt.Sprintf("AssemblyAI: processing (%ds elapsed)", int(elapsed))
	default:
		if audioDuration > 0 {
			return 18, "AssemblyAI: queued (~18% estimate)"
		}
		return 12, "AssemblyAI: queued"
	}
}

func (a *App) probeDuration(path string) (float64, error) {
	cmd := newCommand(a.ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		path,
	)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return 0, errors.New(msg)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return 0, errors.New("ffprobe returned empty duration")
	}
	duration, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	return duration, nil
}

func (a *App) probeVideoStream(path string) (videoStreamMeta, error) {
	cmd := newCommand(a.ffprobePath,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height,r_frame_rate:stream_tags=rotate:stream_side_data=rotation:format=duration",
		"-of", "json",
		path,
	)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return videoStreamMeta{}, errors.New(msg)
	}

	var payload struct {
		Streams []struct {
			Width      int    `json:"width"`
			Height     int    `json:"height"`
			RFrameRate string `json:"r_frame_rate"`
			Tags       struct {
				Rotate string `json:"rotate"`
			} `json:"tags"`
			SideDataList []struct {
				Rotation float64 `json:"rotation"`
			} `json:"side_data_list"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		return videoStreamMeta{}, err
	}
	if len(payload.Streams) == 0 {
		return videoStreamMeta{}, errors.New("ffprobe returned no video stream")
	}

	meta := videoStreamMeta{
		Width:  payload.Streams[0].Width,
		Height: payload.Streams[0].Height,
		FPS:    parseFFprobeRate(payload.Streams[0].RFrameRate),
	}
	if payload.Streams[0].Tags.Rotate != "" {
		if rotation, err := strconv.ParseFloat(payload.Streams[0].Tags.Rotate, 64); err == nil {
			meta.Rotation = rotation
		}
	}
	if meta.Rotation == 0 && len(payload.Streams[0].SideDataList) > 0 {
		meta.Rotation = payload.Streams[0].SideDataList[0].Rotation
	}
	if int(math.Abs(meta.Rotation))%180 == 90 {
		meta.Width, meta.Height = meta.Height, meta.Width
	}
	if payload.Format.Duration != "" {
		if duration, err := strconv.ParseFloat(payload.Format.Duration, 64); err == nil {
			meta.Duration = duration
		}
	}
	if meta.FPS <= 0 {
		meta.FPS = 25
	}
	return meta, nil
}

func (a *App) ensureTools() error {
	if a.ffmpegPath == "" {
		return errors.New("ffmpeg not found in PATH")
	}
	if a.ffprobePath == "" {
		return errors.New("ffprobe not found in PATH")
	}
	return nil
}

func (a *App) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (a *App) writeError(w http.ResponseWriter, status int, message string) {
	a.writeJSON(w, status, apiError{Error: message})
}

func streamJSON(w http.ResponseWriter, fn func(send func(progressEvent))) {
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	encoder := json.NewEncoder(w)
	send := func(event progressEvent) {
		_ = encoder.Encode(event)
		flusher.Flush()
	}
	fn(send)
	time.Sleep(150 * time.Millisecond)
}

func (a *App) runFFmpegCommand(executable string, args []string, totalSeconds float64, send func(progressEvent)) error {
	cmd := newCommand(executable, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	a.mu.Lock()
	a.currentCmd = cmd
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		if a.currentCmd == cmd {
			a.currentCmd = nil
		}
		a.mu.Unlock()
	}()

	if err := cmd.Start(); err != nil {
		return err
	}

	progressDone := make(chan struct{})
	var diagnosticsMu sync.Mutex
	diagnostics := []string{}
	recordDiagnostic := func(line string) {
		diagnosticsMu.Lock()
		defer diagnosticsMu.Unlock()
		diagnostics = append(diagnostics, line)
		if len(diagnostics) > 12 {
			diagnostics = diagnostics[len(diagnostics)-12:]
		}
	}
	go func() {
		scanner := bufio.NewScanner(stdout)
		progress := map[string]string{}
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			progress[parts[0]] = parts[1]
			if parts[0] == "progress" {
				if send != nil {
					send(parseFFmpegProgress(progress, totalSeconds))
				}
				progress = map[string]string{}
			}
		}
	}()
	go func() {
		defer close(progressDone)
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			if event, ok := parseFFmpegStderrProgress(line, totalSeconds); ok {
				if send != nil {
					send(event)
				}
				continue
			}
			if shouldIgnoreFFmpegLogLine(line) {
				continue
			}
			recordDiagnostic(line)
			if send != nil {
				send(progressEvent{Message: line})
			}
		}
	}()

	err = cmd.Wait()
	<-progressDone
	if err != nil {
		diagnosticsMu.Lock()
		message := strings.Join(diagnostics, "\n")
		diagnosticsMu.Unlock()
		if message != "" {
			return errors.New(message)
		}
		return err
	}
	return nil
}

func parseFFmpegProgress(values map[string]string, totalSeconds float64) progressEvent {
	outTime := parseFFmpegProgressTime(values["out_time_ms"], values["out_time"])
	percent := 0.0
	if totalSeconds > 0 {
		percent = math.Min(100, (outTime/totalSeconds)*100)
	}
	timeValue := values["out_time"]
	if timeValue == "" {
		timeValue = "00:00:00.000000"
	}
	speedValue := values["speed"]
	if speedValue == "" {
		speedValue = "-"
	}
	message := fmt.Sprintf("ffmpeg %.1f%% | time=%s | speed=%s", percent, timeValue, speedValue)
	return progressEvent{
		Percent: percent,
		Message: message,
	}
}

func parseFFmpegProgressTime(outTimeMS, outTime string) float64 {
	if outTimeMS != "" {
		if ms, err := strconv.ParseFloat(outTimeMS, 64); err == nil {
			return ms / 1000000
		}
	}
	parts := strings.Split(outTime, ":")
	if len(parts) != 3 {
		return 0
	}
	hours, _ := strconv.ParseFloat(parts[0], 64)
	minutes, _ := strconv.ParseFloat(parts[1], 64)
	seconds, _ := strconv.ParseFloat(parts[2], 64)
	return hours*3600 + minutes*60 + seconds
}

func parseFFmpegStderrProgress(line string, totalSeconds float64) (progressEvent, bool) {
	if !strings.Contains(line, "time=") {
		return progressEvent{}, false
	}
	timeValue := extractFFmpegKV(line, "time")
	if timeValue == "" {
		return progressEvent{}, false
	}
	outTime := parseFFmpegProgressTime("", timeValue)
	percent := 0.0
	if totalSeconds > 0 {
		percent = math.Min(100, (outTime/totalSeconds)*100)
	}
	speedValue := extractFFmpegKV(line, "speed")
	if speedValue == "" {
		speedValue = "-"
	}
	return progressEvent{
		Percent: percent,
		Message: fmt.Sprintf("ffmpeg %.1f%% | time=%s | speed=%s", percent, timeValue, speedValue),
	}, true
}

func extractFFmpegKV(line, key string) string {
	index := strings.Index(line, key+"=")
	if index < 0 {
		return ""
	}
	value := strings.TrimSpace(line[index+len(key)+1:])
	if value == "" {
		return ""
	}
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSpace(fields[0])
}

func shouldIgnoreFFmpegLogLine(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	if lower == "" {
		return true
	}
	if strings.HasPrefix(lower, "video:") || strings.Contains(lower, "muxing overhead") {
		return true
	}
	return false
}

func validateExistingFile(path, field string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("%s is required", field)
	}
	if !strings.Contains(path, `\`) && !strings.Contains(path, `/`) {
		return fmt.Errorf("%s must be a full file path, not just a file name", field)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%s does not exist", field)
	}
	if info.IsDir() {
		return fmt.Errorf("%s must point to a file", field)
	}
	return nil
}

func describeDelay(delay float64) string {
	if math.Abs(delay) < 0.010 {
		return "Почти идеально: сдвиг меньше 10 мс."
	}
	if delay > 0 {
		return fmt.Sprintf("Мастер-аудио стартует раньше видео примерно на %.0f мс. Для точного sync нужно подрезать начало внешнего аудио.", delay*1000)
	}
	return fmt.Sprintf("Видео стартует раньше мастер-аудио примерно на %.0f мс. Для точного sync нужно подрезать начало видео.", math.Abs(delay*1000))
}

func buildRenderSummary(delay float64) string {
	if delay >= 0 {
		return "Точный рендер будет выполнять `atrim` для внешнего аудио и полное перекодирование видео вместо `-c:v copy`."
	}
	return "Точный рендер будет выполнять `trim/setpts` для видео и полное перекодирование, чтобы не зависеть от keyframe."
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func round(value float64, digits int) float64 {
	pow := math.Pow(10, float64(digits))
	return math.Round(value*pow) / pow
}

func trimFloat(value float64, digits int) string {
	return strconv.FormatFloat(round(value, digits), 'f', -1, 64)
}

func resolveSyncOutputPath(videoPath, rawOutput string) string {
	outputPath := strings.TrimSpace(rawOutput)
	ext := filepath.Ext(videoPath)
	if ext == "" {
		ext = ".mp4"
	}
	defaultName := buildSyncOutputName(videoPath, ext)
	if outputPath == "" {
		return filepath.Join(filepath.Dir(videoPath), defaultName)
	}
	if looksLikeDirectoryPath(outputPath) {
		return filepath.Join(outputPath, defaultName)
	}
	return outputPath
}

func resolveMulticamOutputPath(masterAudioPath, rawOutput string) string {
	outputPath := strings.TrimSpace(rawOutput)
	if outputPath == "" {
		return nextAvailableMulticamOutputPath(filepath.Dir(masterAudioPath))
	}
	if looksLikeDirectoryPath(outputPath) {
		return nextAvailableMulticamOutputPath(outputPath)
	}
	return outputPath
}

func defaultMulticamOutputName() string {
	return "multicam_" + time.Now().Format("01_02") + ".mp4"
}

func nextAvailableMulticamOutputPath(dir string) string {
	baseDir := strings.TrimSpace(dir)
	if baseDir == "" {
		baseDir = "."
	}
	defaultName := defaultMulticamOutputName()
	first := filepath.Join(baseDir, defaultName)
	if _, err := os.Stat(first); errors.Is(err, os.ErrNotExist) {
		return first
	}
	stem := strings.TrimSuffix(defaultName, filepath.Ext(defaultName))
	ext := filepath.Ext(defaultName)
	for index := 1; index < 1000; index++ {
		candidate := filepath.Join(baseDir, fmt.Sprintf("%s_%03d%s", stem, index, ext))
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
	return filepath.Join(baseDir, fmt.Sprintf("%s_%d%s", stem, time.Now().Unix(), ext))
}

func stageInputPathForWindows(path string) (string, func(), error) {
	if runtime.GOOS != "windows" || !containsNonASCII(path) {
		return path, func() {}, nil
	}

	if shortPath := getWindowsShortPath(path); shortPath != "" && !containsNonASCII(shortPath) {
		return shortPath, func() {}, nil
	}

	stagingRoot := filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime", "analysis-temp")
	if err := os.MkdirAll(stagingRoot, 0755); err != nil {
		return "", nil, err
	}

	tempDir, err := os.MkdirTemp(stagingRoot, "autosyncstudio-input-")
	if err != nil {
		return "", nil, err
	}

	targetPath := filepath.Join(tempDir, "input"+filepath.Ext(path))
	if err := copyFile(path, targetPath); err != nil {
		_ = os.RemoveAll(tempDir)
		return "", nil, err
	}

	return targetPath, func() { _ = os.RemoveAll(tempDir) }, nil
}

func stageInputPathForWindowsInDir(path, stagingRoot string) (string, func(), error) {
	if runtime.GOOS != "windows" || !containsNonASCII(path) {
		return path, func() {}, nil
	}
	if shortPath := getWindowsShortPath(path); shortPath != "" && !containsNonASCII(shortPath) {
		return shortPath, func() {}, nil
	}
	if err := os.MkdirAll(stagingRoot, 0755); err != nil {
		return "", nil, err
	}
	tempDir, err := os.MkdirTemp(stagingRoot, "input-")
	if err != nil {
		return "", nil, err
	}
	targetPath := filepath.Join(tempDir, "input"+filepath.Ext(path))
	if err := copyFile(path, targetPath); err != nil {
		_ = os.RemoveAll(tempDir)
		return "", nil, err
	}
	return targetPath, func() {
		_ = os.RemoveAll(tempDir)
		cleanupDirectoryIfEmpty(stagingRoot)
	}, nil
}

func ensureOutputStagingRoot(outputDir string) string {
	return filepath.Join(outputDir, ".autosync-temp")
}

func runtimeWorkspaceRoot() string {
	exePath, err := os.Executable()
	if err == nil && exePath != "" {
		return filepath.Dir(exePath)
	}
	wd, err := os.Getwd()
	if err == nil && wd != "" {
		return wd
	}
	return "."
}

func stageOutputPathForWindows(path, stagingRoot string) (string, func() error, func(), error) {
	if runtime.GOOS != "windows" {
		return path, func() error { return nil }, func() {}, nil
	}
	if !containsNonASCII(path) {
		return path, func() error { return nil }, func() {}, nil
	}
	parentDir := filepath.Dir(path)
	fileName := filepath.Base(path)
	if shortParent := getWindowsShortPath(parentDir); shortParent != "" && !containsNonASCII(shortParent) && !containsNonASCII(fileName) {
		directPath := filepath.Join(shortParent, fileName)
		return directPath, func() error { return nil }, func() {}, nil
	}
	if err := os.MkdirAll(stagingRoot, 0755); err != nil {
		return "", nil, nil, err
	}

	tempDir, err := os.MkdirTemp(stagingRoot, "output-")
	if err != nil {
		return "", nil, nil, err
	}

	stagedPath := filepath.Join(tempDir, "output"+filepath.Ext(path))
	finalize := func() error {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		return copyFile(stagedPath, path)
	}

	cleanup := func() {
		_ = os.RemoveAll(tempDir)
		cleanupDirectoryIfEmpty(stagingRoot)
	}
	return stagedPath, finalize, cleanup, nil
}

func stageAtomicMulticamOutputPath(path, stagingRoot string) (string, func() error, func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", nil, nil, err
	}
	renderDir := filepath.Dir(path)
	finalPath := path
	if runtime.GOOS == "windows" && containsNonASCII(path) {
		fileName := filepath.Base(path)
		if shortParent := getWindowsShortPath(renderDir); shortParent != "" && !containsNonASCII(shortParent) && !containsNonASCII(fileName) {
			renderDir = shortParent
			finalPath = filepath.Join(shortParent, fileName)
		} else {
			if err := os.MkdirAll(stagingRoot, 0755); err != nil {
				return "", nil, nil, err
			}
			renderDir = stagingRoot
		}
	}

	temp, err := os.CreateTemp(renderDir, ".autosync-render-*.partial"+filepath.Ext(path))
	if err != nil {
		return "", nil, nil, err
	}
	stagedPath := temp.Name()
	if err := temp.Close(); err != nil {
		_ = os.Remove(stagedPath)
		return "", nil, nil, err
	}
	if err := os.Remove(stagedPath); err != nil {
		return "", nil, nil, err
	}

	finalize := func() error {
		if finalPath != path && filepath.Dir(finalPath) != filepath.Dir(stagedPath) {
			return errors.New("multicam atomic finalize requires output and staged file in the same directory")
		}
		if err := os.Remove(finalPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return os.Rename(stagedPath, finalPath)
	}
	cleanup := func() {
		_ = os.Remove(stagedPath)
		cleanupDirectoryIfEmpty(stagingRoot)
	}
	return stagedPath, finalize, cleanup, nil
}

func cleanupFailedMulticamOutput(path string) {
	info, err := os.Stat(path)
	if err == nil && info.Size() == 0 {
		_ = os.Remove(path)
	}
}

func buildSyncOutputName(videoPath, ext string) string {
	baseName := strings.TrimSuffix(filepath.Base(videoPath), filepath.Ext(videoPath))
	return fmt.Sprintf("%s_%s_sync%s", baseName, fileTimestampTag(videoPath), ext)
}

func fileTimestampTag(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return time.Now().Format("20060102_150405")
	}
	return info.ModTime().Format("20060102_150405")
}

func cleanupDirectoryIfEmpty(path string) {
	entries, err := os.ReadDir(path)
	if err != nil || len(entries) != 0 {
		return
	}
	_ = os.Remove(path)
}

func looksLikeDirectoryPath(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}
	if strings.HasSuffix(path, `\`) || strings.HasSuffix(path, `/`) {
		return true
	}
	if info, err := os.Stat(path); err == nil {
		return info.IsDir()
	}
	return filepath.Ext(path) == ""
}

func containsNonASCII(value string) bool {
	for _, r := range value {
		if r > 127 {
			return true
		}
	}
	return false
}

func copyFile(src, dst string) error {
	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	output, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer output.Close()

	if _, err := io.Copy(output, input); err != nil {
		return err
	}
	return output.Close()
}

func windowsPickFile(kind string) (string, error) {
	filter := "All files (*.*)|*.*"
	multiselect := "$false"
	switch strings.TrimSpace(strings.ToLower(kind)) {
	case "video":
		filter = "Video files (*.mp4;*.mov;*.mkv;*.mxf;*.avi)|*.mp4;*.mov;*.mkv;*.mxf;*.avi|All files (*.*)|*.*"
	case "audio", "master-audio":
		filter = "Audio files (*.wav;*.mp3;*.m4a;*.aac;*.flac)|*.wav;*.mp3;*.m4a;*.aac;*.flac|All files (*.*)|*.*"
	case "mic-audio", "mic-audio-multi", "microphones":
		filter = "Audio files (*.wav;*.mp3;*.m4a;*.aac;*.flac)|*.wav;*.mp3;*.m4a;*.aac;*.flac|All files (*.*)|*.*"
		multiselect = "$true"
	case "camera-multi", "cameras":
		filter = "Video files (*.mp4;*.mov;*.mkv;*.mxf;*.avi)|*.mp4;*.mov;*.mkv;*.mxf;*.avi|All files (*.*)|*.*"
		multiselect = "$true"
	}

	script := fmt.Sprintf("Add-Type -AssemblyName System.Windows.Forms\n$dialog = New-Object System.Windows.Forms.OpenFileDialog\n$dialog.Filter = '%s'\n$dialog.Multiselect = %s\nif ($dialog.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {\n  $selected = if ($dialog.Multiselect) { [string]::Join(\"`n\", $dialog.FileNames) } else { $dialog.FileName }\n  $bytes = [System.Text.Encoding]::UTF8.GetBytes($selected)\n  Write-Output ([Convert]::ToBase64String($bytes))\n}", strings.ReplaceAll(filter, `'`, `''`), multiselect)

	cmd := newCommand("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-STA", "-Command", script)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return "", nil
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func windowsPickDirectory() (string, error) {
	script := `Add-Type -AssemblyName System.Windows.Forms
$dialog = New-Object System.Windows.Forms.OpenFileDialog
$dialog.Filter = 'Folders|*.none'
$dialog.CheckFileExists = $false
$dialog.CheckPathExists = $true
$dialog.ValidateNames = $false
$dialog.FileName = 'Выбрать папку'
if ($dialog.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {
  $selected = Split-Path -Parent $dialog.FileName
  if ([string]::IsNullOrWhiteSpace($selected)) {
    $selected = $dialog.FileName
  }
  $bytes = [System.Text.Encoding]::UTF8.GetBytes($selected)
  Write-Output ([Convert]::ToBase64String($bytes))
}`

	cmd := newCommand("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-STA", "-Command", script)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return "", nil
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func windowsPickSave(kind, currentPath string) (string, error) {
	filter := "MP4 files (*.mp4)|*.mp4|All files (*.*)|*.*"
	defaultExt := "mp4"
	fileName := ""
	initialDir := ""

	currentPath = strings.TrimSpace(currentPath)
	if currentPath != "" {
		if looksLikeDirectoryPath(currentPath) {
			initialDir = currentPath
		} else {
			initialDir = filepath.Dir(currentPath)
			fileName = filepath.Base(currentPath)
		}
	}

	switch strings.TrimSpace(strings.ToLower(kind)) {
	case "multicam-output":
		if fileName == "" {
			fileName = "multicam_result.mp4"
		}
	default:
		if fileName == "" {
			fileName = "result.mp4"
		}
	}

	script := fmt.Sprintf("Add-Type -AssemblyName System.Windows.Forms\n$dialog = New-Object System.Windows.Forms.SaveFileDialog\n$dialog.Filter = '%s'\n$dialog.DefaultExt = '%s'\n$dialog.AddExtension = $true\n$dialog.OverwritePrompt = $true\n$dialog.FileName = '%s'\nif ('%s' -ne '') { $dialog.InitialDirectory = '%s' }\nif ($dialog.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {\n  $bytes = [System.Text.Encoding]::UTF8.GetBytes($dialog.FileName)\n  Write-Output ([Convert]::ToBase64String($bytes))\n}",
		strings.ReplaceAll(filter, `'`, `''`),
		strings.ReplaceAll(defaultExt, `'`, `''`),
		strings.ReplaceAll(fileName, `'`, `''`),
		strings.ReplaceAll(initialDir, `'`, `''`),
		strings.ReplaceAll(initialDir, `'`, `''`),
	)

	cmd := newCommand("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-STA", "-Command", script)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return "", nil
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func buildCameraAlignPlan(cameraPath string, delaySeconds float64, outputDir, preset string, crf int, confidence float64, backend executionPlan) multicamExportPlan {
	baseName := strings.TrimSuffix(filepath.Base(cameraPath), filepath.Ext(cameraPath))
	targetDir := outputDir
	if targetDir == "" {
		targetDir = filepath.Dir(cameraPath)
	}
	outputPath := filepath.Join(targetDir, baseName+"_aligned.mp4")

	ffmpegArgs := []string{"-y", "-i", cameraPath}
	strategy := ""
	if delaySeconds >= 0 {
		filter := fmt.Sprintf("tpad=start_duration=%.6f:start_mode=add:color=black,setpts=PTS-STARTPTS", delaySeconds)
		ffmpegArgs = append(ffmpegArgs,
			"-vf", filter,
			"-an",
			"-pix_fmt", "yuv420p",
		)
		ffmpegArgs = append(ffmpegArgs, videoEncodeArgsForMode(backend.Mode, crf, preset)...)
		ffmpegArgs = append(ffmpegArgs, outputPath)
		strategy = "Камера стартует позже мастера: команда добавляет черный lead-in через tpad и сохраняет video-only mezzanine."
	} else {
		filter := fmt.Sprintf("trim=start=%.6f,setpts=PTS-STARTPTS", math.Abs(delaySeconds))
		ffmpegArgs = append(ffmpegArgs,
			"-vf", filter,
			"-an",
			"-pix_fmt", "yuv420p",
		)
		ffmpegArgs = append(ffmpegArgs, videoEncodeArgsForMode(backend.Mode, crf, preset)...)
		ffmpegArgs = append(ffmpegArgs, outputPath)
		strategy = "Камера стартует раньше мастера: команда подрезает начало и делает точный video-only mezzanine."
	}

	args := append([]string{}, backend.PrefixArgs...)
	args = append(args, ffmpegArgs...)

	return multicamExportPlan{
		Path:         cameraPath,
		DelaySeconds: round(delaySeconds, 3),
		DelayMs:      int(math.Round(delaySeconds * 1000)),
		Confidence:   round(confidence, 3),
		OutputPath:   outputPath,
		Strategy:     strategy,
		Command:      shellJoin(append([]string{backend.Executable}, args...)),
	}
}

func (a *App) renderAlignedCamera(inputPath, outputPath string, delaySeconds float64, preset string, crf int, backend executionPlan) error {
	ffmpegArgs := []string{"-y", "-i", inputPath}
	if delaySeconds >= 0 {
		filter := fmt.Sprintf("tpad=start_duration=%.6f:start_mode=add:color=black,setpts=PTS-STARTPTS", delaySeconds)
		ffmpegArgs = append(ffmpegArgs,
			"-vf", filter,
			"-an",
			"-pix_fmt", "yuv420p",
		)
	} else {
		filter := fmt.Sprintf("trim=start=%.6f,setpts=PTS-STARTPTS", math.Abs(delaySeconds))
		ffmpegArgs = append(ffmpegArgs,
			"-vf", filter,
			"-an",
			"-pix_fmt", "yuv420p",
		)
	}
	ffmpegArgs = append(ffmpegArgs, videoEncodeArgsForMode(backend.Mode, crf, preset)...)
	ffmpegArgs = append(ffmpegArgs, outputPath)

	args := append([]string{}, backend.PrefixArgs...)
	args = append(args, ffmpegArgs...)
	if backend.Cleanup != nil {
		defer backend.Cleanup()
	}
	return a.runFFmpegCommand(backend.Executable, args, 0, nil)
}

func (a *App) resolveExecutionPlan(mode, remoteAddress, remoteSecret, remoteClientPath string, ephemeralRemoteConfig bool) (executionPlan, error) {
	normalized := strings.TrimSpace(strings.ToLower(mode))
	if normalized == "" {
		normalized = "cpu"
	}
	switch normalized {
	case "cpu", "local-cpu":
		if a.ffmpegPath == "" {
			return executionPlan{}, errors.New("ffmpeg not found in PATH")
		}
		return executionPlan{Mode: "cpu", Executable: a.ffmpegPath}, nil
	case "gpu", "local-gpu":
		if a.ffmpegPath == "" {
			return executionPlan{}, errors.New("ffmpeg not found in PATH")
		}
		if !a.supportsNVENC() {
			return executionPlan{}, errors.New("local GPU mode requires ffmpeg with h264_nvenc support")
		}
		return executionPlan{Mode: "gpu", Executable: a.ffmpegPath}, nil
	case "remote", "ffmpeg-over-ip", "remote-gpu":
		clientPath := strings.TrimSpace(remoteClientPath)
		if clientPath == "" && runtime.GOOS == "windows" {
			if tools, err := windowsbundle.EnsureStudioTools(); err == nil && tools.ClientPath != "" {
				clientPath = tools.ClientPath
			}
		}
		if clientPath == "" {
			clientPath = findBinary("ffmpeg-over-ip-client")
		}
		if clientPath == "" && runtime.GOOS == "windows" {
			if tools, err := windowsbundle.EnsureStudioTools(); err == nil && tools.ClientPath != "" {
				clientPath = tools.ClientPath
			}
		}
		if clientPath == "" {
			return executionPlan{}, errors.New("remote mode requires ffmpeg-over-ip-client рядом с программой или в PATH")
		}
		if strings.TrimSpace(remoteAddress) == "" {
			return executionPlan{}, errors.New("remoteAddress is required for ffmpeg-over-ip mode")
		}
		if strings.TrimSpace(remoteSecret) == "" {
			return executionPlan{}, errors.New("remoteSecret is required for ffmpeg-over-ip mode")
		}
		configPath := ""
		cleanup := func() {}
		if ephemeralRemoteConfig {
			var err error
			configPath, cleanup, err = writeTemporaryFFmpegOverIPClientConfig(strings.TrimSpace(remoteAddress), strings.TrimSpace(remoteSecret))
			if err != nil {
				return executionPlan{}, err
			}
		} else {
			var err error
			configPath, err = writeFFmpegOverIPClientConfig(strings.TrimSpace(remoteAddress), strings.TrimSpace(remoteSecret))
			if err != nil {
				return executionPlan{}, err
			}
		}
		prefixArgs := []string{"--config", configPath}
		return executionPlan{
			Mode:       "remote",
			Executable: clientPath,
			PrefixArgs: prefixArgs,
			Cleanup:    cleanup,
		}, nil
	default:
		return executionPlan{}, fmt.Errorf("unknown executionMode: %s", mode)
	}
}

func (a *App) inspectBackendStatus(req backendStatusRequest) backendStatusResponse {
	mode := strings.TrimSpace(strings.ToLower(req.ExecutionMode))
	if mode == "" {
		mode = "cpu"
	}

	switch mode {
	case "cpu", "local-cpu":
		ready := a.ffmpegPath != ""
		return backendStatusResponse{
			Mode:          "cpu",
			OverallStatus: ternaryStatus(ready, "ok", "error"),
			ModeLabel:     "Local CPU",
			ClientStatus:  ternaryText(ready, "ffmpeg ready", "ffmpeg missing"),
			ServerStatus:  "No remote connection required",
			BackendReady:  ready,
			ClientFound:   ready,
			Message:       ternaryText(ready, "Local CPU backend is ready", "ffmpeg not found in PATH"),
		}
	case "gpu", "local-gpu":
		ffmpegReady := a.ffmpegPath != ""
		nvencReady := ffmpegReady && a.supportsNVENC()
		return backendStatusResponse{
			Mode:          "gpu",
			OverallStatus: ternaryStatus(nvencReady, "ok", "error"),
			ModeLabel:     "Local GPU",
			ClientStatus:  ternaryText(ffmpegReady, "ffmpeg ready", "ffmpeg missing"),
			ServerStatus:  ternaryText(nvencReady, "NVENC ready", "NVENC unavailable"),
			BackendReady:  nvencReady,
			ClientFound:   ffmpegReady,
			Message:       ternaryText(nvencReady, "Local GPU backend is ready", "Local GPU mode requires ffmpeg with h264_nvenc support"),
		}
	default:
		clientPath := strings.TrimSpace(req.RemoteClientPath)
		if clientPath == "" && runtime.GOOS == "windows" {
			if tools, err := windowsbundle.EnsureStudioTools(); err == nil && tools.ClientPath != "" {
				clientPath = tools.ClientPath
			}
		}
		if clientPath == "" {
			clientPath = findBinary("ffmpeg-over-ip-client")
		}
		if clientPath == "" && runtime.GOOS == "windows" {
			if tools, err := windowsbundle.EnsureStudioTools(); err == nil && tools.ClientPath != "" {
				clientPath = tools.ClientPath
			}
		}

		address := strings.TrimSpace(req.RemoteAddress)
		clientFound := clientPath != ""
		serverReachable := false
		serverStatus := "Address is required"
		overallStatus := "error"
		message := "Remote backend is not ready"

		switch {
		case address == "":
			serverStatus = "Address is required"
		case !isDialableTCPAddress(address):
			serverStatus = "Address must be host:port"
		default:
			serverReachable = canReachTCP(address, 1500*time.Millisecond)
			serverStatus = ternaryText(serverReachable, "Server reachable", "Server is offline or blocked")
		}

		secretReady := strings.TrimSpace(req.RemoteSecret) != ""
		clientStatus := ternaryText(clientFound, "Managed client ready", "Managed client missing")
		if !secretReady {
			clientStatus = "Secret is required"
		}

		backendReady := clientFound && secretReady && serverReachable
		if backendReady {
			overallStatus = "ok"
			message = "Remote backend is ready"
		} else if clientFound || serverReachable || secretReady {
			overallStatus = "warn"
			message = "Remote backend needs attention"
		}

		return backendStatusResponse{
			Mode:            "remote",
			OverallStatus:   overallStatus,
			ModeLabel:       "Remote ffmpeg-over-ip",
			ClientStatus:    clientStatus,
			ServerStatus:    serverStatus,
			BackendReady:    backendReady,
			ServerReachable: serverReachable,
			ClientFound:     clientFound,
			ResolvedClient:  clientPath,
			ResolvedAddress: address,
			Message:         message,
		}
	}
}

func isDialableTCPAddress(address string) bool {
	host, port, err := net.SplitHostPort(strings.TrimSpace(address))
	if err != nil {
		return false
	}
	if strings.TrimSpace(host) == "" {
		return false
	}
	portValue, err := strconv.Atoi(port)
	return err == nil && portValue >= 1 && portValue <= 65535
}

func canReachTCP(address string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func ternaryText(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}

func ternaryStatus(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}

func comparablePath(path string) string {
	normalized := filepath.Clean(strings.TrimSpace(path))
	if runtime.GOOS == "windows" {
		return strings.ToLower(normalized)
	}
	return normalized
}

func measuredMetricsForPart(path string, trackSlot, partIndex int, measured []multicamCameraResult) (syncMetrics, bool) {
	target := comparablePath(path)
	for _, item := range measured {
		if comparablePath(item.Path) != target {
			continue
		}
		if trackSlot > 0 && item.TrackSlot != trackSlot {
			continue
		}
		if partIndex > 0 && item.PartIndex != partIndex {
			continue
		}
		if item.Duration <= 0 {
			break
		}
		return syncMetrics{
			DelaySeconds:      item.DelaySeconds,
			Confidence:        item.Confidence,
			VideoDuration:     item.Duration,
			ValidationWarning: item.SyncWarning,
		}, true
	}
	return syncMetrics{}, false
}

func measuredMetricsForPath(path string, measured []multicamCameraResult) (syncMetrics, bool) {
	return measuredMetricsForPart(path, 0, 0, measured)
}

func videoCodecForMode(mode string) string {
	if mode == "gpu" || mode == "remote" {
		return "h264_nvenc"
	}
	return "libx264"
}

func (a *App) supportsNVENC() bool {
	if a.ffmpegPath == "" {
		return false
	}
	cmd := newCommand(a.ffmpegPath, "-hide_banner", "-encoders")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "h264_nvenc")
}

func videoPresetForMode(mode, requested string) string {
	if mode == "gpu" || mode == "remote" {
		switch requested {
		case "slow", "medium":
			return "p5"
		case "fast":
			return "p4"
		case "veryfast":
			return "p3"
		default:
			return "p5"
		}
	}
	return requested
}

func videoEncodeArgsForMode(mode string, crf int, preset string) []string {
	if mode == "gpu" || mode == "remote" {
		return []string{
			"-c:v", videoCodecForMode(mode),
			"-preset", videoPresetForMode(mode, preset),
			"-rc", "vbr",
			"-cq", strconv.Itoa(crf),
			"-b:v", "0",
		}
	}
	return []string{
		"-c:v", videoCodecForMode(mode),
		"-preset", videoPresetForMode(mode, preset),
		"-crf", strconv.Itoa(crf),
	}
}

func writeFFmpegOverIPClientConfig(address, secret string) (string, error) {
	content := fmt.Sprintf("{\n  \"address\": %q,\n  \"authSecret\": %q\n}\n", address, secret)
	root := filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime")
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(root, "autosync.ffmpeg-over-ip.client.jsonc")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		return "", err
	}
	return path, nil
}

func writeTemporaryFFmpegOverIPClientConfig(address, secret string) (string, func(), error) {
	content := fmt.Sprintf("{\n  \"address\": %q,\n  \"authSecret\": %q\n}\n", address, secret)
	root := filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime", "temp")
	if err := os.MkdirAll(root, 0755); err != nil {
		return "", func() {}, err
	}
	file, err := os.CreateTemp(root, "ffmpeg-over-ip-*.jsonc")
	if err != nil {
		return "", func() {}, err
	}
	path := file.Name()
	if _, err := file.WriteString(content); err != nil {
		file.Close()
		_ = os.Remove(path)
		return "", func() {}, err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", func() {}, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = os.Remove(path)
		return "", func() {}, err
	}
	return path, func() {
		_ = os.Remove(path)
	}, nil
}

func shellJoin(parts []string) string {
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		quoted = append(quoted, shellQuote(part))
	}
	return strings.Join(quoted, " ")
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func parseFFprobeRate(value string) float64 {
	if value == "" {
		return 0
	}
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		f, _ := strconv.ParseFloat(value, 64)
		return f
	}
	num, err1 := strconv.ParseFloat(parts[0], 64)
	den, err2 := strconv.ParseFloat(parts[1], 64)
	if err1 != nil || err2 != nil || den == 0 {
		return 0
	}
	return num / den
}
