package studioapp

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed tools/pyannote_diarize.py
var pyannoteToolFiles embed.FS

const defaultPyannoteModel = "pyannote/speaker-diarization-community-1"

type pyannoteTestRequest struct {
	MasterAudioPath string                 `json:"masterAudioPath"`
	MeasuredCameras []multicamCameraResult `json:"measuredCameras,omitempty"`
	PythonPath      string                 `json:"pythonPath"`
	HFToken         string                 `json:"hfToken"`
	Device          string                 `json:"device"`
	WindowMode      string                 `json:"windowMode"`
}

type pyannoteTestResponse struct {
	Provider       string              `json:"provider"`
	Model          string              `json:"model"`
	Device         string              `json:"device"`
	WindowMode     string              `json:"windowMode"`
	WindowStart    float64             `json:"windowStart"`
	WindowEnd      float64             `json:"windowEnd"`
	Boundary       float64             `json:"boundary,omitempty"`
	AudioDuration  float64             `json:"audioDuration"`
	ElapsedSeconds float64             `json:"elapsedSeconds"`
	RealtimeFactor float64             `json:"realtimeFactor"`
	CachePath      string              `json:"cachePath"`
	CacheUsed      bool                `json:"cacheUsed"`
	Counts         map[string]int      `json:"counts"`
	Utterances     []AssemblyUtterance `json:"utterances"`
}

type pyannoteTestCache struct {
	Version          int                 `json:"version"`
	CreatedAt        string              `json:"createdAt"`
	Provider         string              `json:"provider"`
	Model            string              `json:"model"`
	RequestedDevice  string              `json:"requestedDevice"`
	DeviceUsed       string              `json:"deviceUsed"`
	NumSpeakers      int                 `json:"numSpeakers"`
	WindowMode       string              `json:"windowMode"`
	WindowStart      float64             `json:"windowStart"`
	WindowEnd        float64             `json:"windowEnd"`
	Boundary         float64             `json:"boundary,omitempty"`
	SourceAudioPath  string              `json:"sourceAudioPath"`
	SourceSize       int64               `json:"sourceSize"`
	SourceModifiedAt string              `json:"sourceModifiedAt"`
	AudioDuration    float64             `json:"audioDuration"`
	ElapsedSeconds   float64             `json:"elapsedSeconds"`
	RealtimeFactor   float64             `json:"realtimeFactor"`
	Counts           map[string]int      `json:"counts"`
	Utterances       []AssemblyUtterance `json:"utterances"`
}

type pyannoteRunnerRequest struct {
	AudioPath   string `json:"audioPath"`
	Model       string `json:"model"`
	Token       string `json:"token"`
	Device      string `json:"device"`
	NumSpeakers int    `json:"numSpeakers"`
}

type pyannoteRunnerResponse struct {
	Model         string              `json:"model"`
	DeviceUsed    string              `json:"deviceUsed"`
	AudioDuration float64             `json:"audioDuration"`
	Utterances    []AssemblyUtterance `json:"utterances"`
	Error         string              `json:"error,omitempty"`
}

func (a *App) handleTestPyannote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req pyannoteTestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := a.runPyannoteTest(r.Context(), req)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, result)
}

func (a *App) runPyannoteTest(ctx context.Context, req pyannoteTestRequest) (pyannoteTestResponse, error) {
	audioPath := strings.TrimSpace(req.MasterAudioPath)
	if audioPath == "" {
		return pyannoteTestResponse{}, errors.New("master audio path is required")
	}
	pythonPath := strings.TrimSpace(req.PythonPath)
	if pythonPath == "" {
		return pyannoteTestResponse{}, errors.New("Python path is required for local PyAnnote")
	}
	if info, err := os.Stat(pythonPath); err != nil || info.IsDir() {
		return pyannoteTestResponse{}, fmt.Errorf("Python path is not a file: %s", pythonPath)
	}
	hfToken := strings.TrimSpace(req.HFToken)
	if hfToken == "" {
		return pyannoteTestResponse{}, errors.New("Hugging Face token is required for pyannote/speaker-diarization-community-1")
	}
	device := normalizePyannoteDevice(req.Device)
	windowMode := normalizePyannoteWindowMode(req.WindowMode)
	masterDuration, err := a.probeDuration(audioPath)
	if err != nil {
		return pyannoteTestResponse{}, err
	}
	if masterDuration <= 0 {
		return pyannoteTestResponse{}, errors.New("master audio has invalid duration")
	}

	windowStart, windowEnd, boundary, err := resolvePyannoteTestWindow(windowMode, req.MeasuredCameras, masterDuration)
	if err != nil {
		return pyannoteTestResponse{}, err
	}
	cachePath := pyannoteTestCachePath(audioPath, windowMode)
	if cache, ok, err := loadPyannoteTestCache(cachePath, audioPath, defaultPyannoteModel, device, windowMode, windowStart, windowEnd); err == nil && ok {
		return pyannoteTestResponse{
			Provider:       cache.Provider,
			Model:          cache.Model,
			Device:         cache.DeviceUsed,
			WindowMode:     cache.WindowMode,
			WindowStart:    cache.WindowStart,
			WindowEnd:      cache.WindowEnd,
			Boundary:       cache.Boundary,
			AudioDuration:  cache.AudioDuration,
			ElapsedSeconds: cache.ElapsedSeconds,
			RealtimeFactor: cache.RealtimeFactor,
			CachePath:      cachePath,
			CacheUsed:      true,
			Counts:         cache.Counts,
			Utterances:     cache.Utterances,
		}, nil
	}

	tempRoot := filepath.Join(runtimeWorkspaceRoot(), ".autosync-runtime", "pyannote-test")
	if err := os.MkdirAll(tempRoot, 0755); err != nil {
		return pyannoteTestResponse{}, err
	}
	runnerPath, err := materializePyannoteRunner(tempRoot)
	if err != nil {
		return pyannoteTestResponse{}, err
	}
	stagedAudioPath, cleanupAudio, err := stageInputPathForWindowsInDir(audioPath, tempRoot)
	if err != nil {
		return pyannoteTestResponse{}, err
	}
	defer cleanupAudio()
	tempWav := filepath.Join(tempRoot, fmt.Sprintf("pyannote_window_%d.wav", time.Now().UnixNano()))
	defer os.Remove(tempWav)

	duration := math.Max(0, windowEnd-windowStart)
	if duration <= 0 {
		return pyannoteTestResponse{}, errors.New("selected PyAnnote test window is empty")
	}
	ffmpegArgs := []string{
		"-y",
		"-ss", formatFFmpegSeconds(windowStart),
		"-t", formatFFmpegSeconds(duration),
		"-i", stagedAudioPath,
		"-vn",
		"-ar", "16000",
		"-ac", "1",
		"-c:a", "pcm_s16le",
		tempWav,
	}
	cmd := newCommand(a.ffmpegPath, ffmpegArgs...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return pyannoteTestResponse{}, fmt.Errorf("prepare PyAnnote test wav: %s", msg)
	}

	started := time.Now()
	runnerReq := pyannoteRunnerRequest{
		AudioPath:   tempWav,
		Model:       defaultPyannoteModel,
		Token:       hfToken,
		Device:      device,
		NumSpeakers: 2,
	}
	runnerRes, err := runPyannoteRunner(ctx, pythonPath, runnerPath, runnerReq)
	if err != nil {
		return pyannoteTestResponse{}, err
	}
	elapsed := time.Since(started).Seconds()
	absoluteUtterances := make([]AssemblyUtterance, 0, len(runnerRes.Utterances))
	for _, utterance := range runnerRes.Utterances {
		utterance.Start += int(math.Round(windowStart * 1000))
		utterance.End += int(math.Round(windowStart * 1000))
		absoluteUtterances = append(absoluteUtterances, utterance)
	}
	counts := countUtterancesBySpeaker(absoluteUtterances)
	audioDuration := runnerRes.AudioDuration
	if audioDuration <= 0 {
		audioDuration = duration
	}
	realtimeFactor := 0.0
	if audioDuration > 0 {
		realtimeFactor = elapsed / audioDuration
	}
	response := pyannoteTestResponse{
		Provider:       "pyannote",
		Model:          defaultPyannoteModel,
		Device:         strings.TrimSpace(runnerRes.DeviceUsed),
		WindowMode:     windowMode,
		WindowStart:    round(windowStart, 3),
		WindowEnd:      round(windowEnd, 3),
		Boundary:       round(boundary, 3),
		AudioDuration:  round(audioDuration, 3),
		ElapsedSeconds: round(elapsed, 3),
		RealtimeFactor: round(realtimeFactor, 3),
		CachePath:      cachePath,
		CacheUsed:      false,
		Counts:         counts,
		Utterances:     absoluteUtterances,
	}
	if response.Device == "" {
		response.Device = device
	}
	if err := savePyannoteTestCache(cachePath, audioPath, device, response); err != nil {
		return response, nil
	}
	return response, nil
}

func normalizePyannoteDevice(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "cpu", "cuda":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "auto"
	}
}

func normalizePyannoteWindowMode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "5m":
		return "5m"
	case "cuts4m":
		return "cuts4m"
	default:
		return "2m"
	}
}

func resolvePyannoteTestWindow(mode string, measured []multicamCameraResult, masterDuration float64) (float64, float64, float64, error) {
	start := firstAvailableMasterStartFromMeasured(measured)
	length := 120.0
	boundary := 0.0
	switch mode {
	case "5m":
		length = 300
	case "cuts4m":
		boundary = firstMeasuredPartBoundary(measured)
		if boundary <= 0 {
			return 0, 0, 0, errors.New("part boundary not found; run Analyze first or choose 2/5 minute PyAnnote test")
		}
		start = math.Max(0, boundary-240)
		length = 480
	default:
		length = 120
	}
	end := math.Min(masterDuration, start+length)
	if mode == "cuts4m" {
		end = math.Min(masterDuration, boundary+240)
	}
	if end <= start {
		return 0, 0, 0, errors.New("selected PyAnnote test window is outside the master audio")
	}
	return start, end, boundary, nil
}

func firstAvailableMasterStartFromMeasured(measured []multicamCameraResult) float64 {
	best := math.MaxFloat64
	for _, camera := range measured {
		if camera.Duration <= 0 {
			continue
		}
		start := camera.CoverageStart
		if start == 0 && camera.DelaySeconds > 0 {
			start = camera.DelaySeconds
		}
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

func firstMeasuredPartBoundary(measured []multicamCameraResult) float64 {
	best := math.MaxFloat64
	for _, camera := range measured {
		if camera.PartIndex <= 1 {
			continue
		}
		if camera.DelaySeconds > 0 && camera.DelaySeconds < best {
			best = camera.DelaySeconds
		}
	}
	if best == math.MaxFloat64 {
		return 0
	}
	return best
}

func pyannoteTestCachePath(audioPath, windowMode string) string {
	dir := filepath.Dir(audioPath)
	base := strings.TrimSuffix(filepath.Base(audioPath), filepath.Ext(audioPath))
	if strings.TrimSpace(base) == "" || base == "." {
		base = "master_audio"
	}
	suffix := "2m"
	switch normalizePyannoteWindowMode(windowMode) {
	case "5m":
		suffix = "5m"
	case "cuts4m":
		suffix = "cuts_4m"
	}
	return filepath.Join(dir, fmt.Sprintf("%s_pyannote_test_%s.json", base, suffix))
}

func loadPyannoteTestCache(cachePath, audioPath, model, device, windowMode string, windowStart, windowEnd float64) (pyannoteTestCache, bool, error) {
	info, err := os.Stat(audioPath)
	if err != nil {
		return pyannoteTestCache{}, false, err
	}
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return pyannoteTestCache{}, false, err
	}
	var cache pyannoteTestCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return pyannoteTestCache{}, false, err
	}
	if cache.Version != 1 ||
		cache.Provider != "pyannote" ||
		cache.Model != model ||
		cache.RequestedDevice != device ||
		cache.NumSpeakers != 2 ||
		cache.WindowMode != windowMode ||
		math.Abs(cache.WindowStart-windowStart) > 0.001 ||
		math.Abs(cache.WindowEnd-windowEnd) > 0.001 ||
		comparablePath(cache.SourceAudioPath) != comparablePath(audioPath) ||
		cache.SourceSize != info.Size() ||
		strings.TrimSpace(cache.SourceModifiedAt) != sourceModifiedAtForCache(info) ||
		len(cache.Utterances) == 0 {
		return pyannoteTestCache{}, false, nil
	}
	return cache, true, nil
}

func savePyannoteTestCache(cachePath, audioPath, requestedDevice string, result pyannoteTestResponse) error {
	info, err := os.Stat(audioPath)
	if err != nil {
		return err
	}
	cache := pyannoteTestCache{
		Version:          1,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		Provider:         "pyannote",
		Model:            result.Model,
		RequestedDevice:  requestedDevice,
		DeviceUsed:       result.Device,
		NumSpeakers:      2,
		WindowMode:       result.WindowMode,
		WindowStart:      result.WindowStart,
		WindowEnd:        result.WindowEnd,
		Boundary:         result.Boundary,
		SourceAudioPath:  audioPath,
		SourceSize:       info.Size(),
		SourceModifiedAt: sourceModifiedAtForCache(info),
		AudioDuration:    result.AudioDuration,
		ElapsedSeconds:   result.ElapsedSeconds,
		RealtimeFactor:   result.RealtimeFactor,
		Counts:           result.Counts,
		Utterances:       result.Utterances,
	}
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cachePath, data, 0644)
}

func materializePyannoteRunner(tempRoot string) (string, error) {
	data, err := fs.ReadFile(pyannoteToolFiles, "tools/pyannote_diarize.py")
	if err != nil {
		return "", err
	}
	path := filepath.Join(tempRoot, "pyannote_diarize.py")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
}

func runPyannoteRunner(ctx context.Context, pythonPath, runnerPath string, req pyannoteRunnerRequest) (pyannoteRunnerResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	body, err := json.Marshal(req)
	if err != nil {
		return pyannoteRunnerResponse{}, err
	}
	cmd := newCommand(pythonPath, runnerPath)
	cmd.Stdin = bytes.NewReader(body)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		return pyannoteRunnerResponse{}, fmt.Errorf("PyAnnote runner failed: %s", msg)
	}
	var res pyannoteRunnerResponse
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return pyannoteRunnerResponse{}, fmt.Errorf("PyAnnote runner returned invalid JSON: %v; stderr: %s", err, msg)
		}
		return pyannoteRunnerResponse{}, fmt.Errorf("PyAnnote runner returned invalid JSON: %v", err)
	}
	if strings.TrimSpace(res.Error) != "" {
		return pyannoteRunnerResponse{}, errors.New(res.Error)
	}
	sort.SliceStable(res.Utterances, func(i, j int) bool {
		return res.Utterances[i].Start < res.Utterances[j].Start
	})
	return res, nil
}

func countUtterancesBySpeaker(utterances []AssemblyUtterance) map[string]int {
	counts := map[string]int{}
	for _, utterance := range utterances {
		speaker := strings.TrimSpace(utterance.Speaker)
		if speaker == "" {
			speaker = "UNKNOWN"
		}
		counts[speaker]++
	}
	return counts
}

func formatFFmpegSeconds(value float64) string {
	return strconvFormatFloat(math.Max(0, value), 3)
}

func strconvFormatFloat(value float64, precision int) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.*f", precision, value), "0"), ".")
}
