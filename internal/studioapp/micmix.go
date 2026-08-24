package studioapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	defaultMicMixAnalyzeSeconds = 300.0
	defaultMicMixMaxLagSeconds  = 900.0
	minMicMixConfidence         = 0.08
	warnMicMixConfidence        = 0.18
)

type micMixRequest struct {
	AudioPaths     []string `json:"audioPaths"`
	OutputDir      string   `json:"outputDir,omitempty"`
	AnalyzeSeconds float64  `json:"analyzeSeconds,omitempty"`
	MaxLagSeconds  float64  `json:"maxLagSeconds,omitempty"`
}

type micMixTrackPlan struct {
	Index         int     `json:"index"`
	Label         string  `json:"label"`
	Path          string  `json:"path"`
	DelaySeconds  float64 `json:"delaySeconds"`
	OffsetSeconds float64 `json:"offsetSeconds"`
	Duration      float64 `json:"duration"`
	Confidence    float64 `json:"confidence"`
	Reference     bool    `json:"reference,omitempty"`
	Warning       string  `json:"warning,omitempty"`
}

type micMixResponse struct {
	OutputPath     string             `json:"outputPath"`
	PlanPath       string             `json:"planPath,omitempty"`
	Command        string             `json:"command,omitempty"`
	Duration       float64            `json:"duration"`
	DurationText   string             `json:"durationText,omitempty"`
	ReferencePath  string             `json:"referencePath"`
	MixMode        string             `json:"mixMode"`
	Status         string             `json:"status"`
	Error          string             `json:"error,omitempty"`
	Warnings       []string           `json:"warnings,omitempty"`
	Mics           []micMixTrackPlan  `json:"mics"`
	FilterGraph    string             `json:"filterGraph,omitempty"`
	GeneratedAt    string             `json:"generatedAt,omitempty"`
	AnalysisWindow map[string]float64 `json:"analysisWindow,omitempty"`
}

type micMixBuildPlan struct {
	Response          micMixResponse
	Args              []string
	FilterGraph       string
	OriginalPaths     []string
	StagedInputPaths  []string
	StagedOutputPath  string
	FilterScriptPath  string
	FinalizeOutput    func() error
	CleanupOutput     func()
	CleanupInputs     []func()
	CleanupFilterFile func()
}

type audioSyncMetrics struct {
	DelaySeconds float64
	Confidence   float64
	Duration     float64
}

func (a *App) handlePrepareMicMix(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		a.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req micMixRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := a.prepareMicMix(req)
	if err != nil {
		if result.PlanPath != "" {
			a.writeJSON(w, http.StatusOK, result)
			return
		}
		a.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	a.writeJSON(w, http.StatusOK, result)
}

func (a *App) prepareMicMix(req micMixRequest) (micMixResponse, error) {
	if err := a.ensureTools(); err != nil {
		return micMixResponse{}, err
	}
	paths := uniqueNonEmptyPaths(req.AudioPaths)
	if len(paths) == 0 {
		return micMixResponse{}, errors.New("at least one microphone audio file is required")
	}
	for _, path := range paths {
		if err := validateExistingFile(path, "audioPaths"); err != nil {
			return micMixResponse{}, err
		}
	}
	if req.AnalyzeSeconds <= 0 {
		req.AnalyzeSeconds = defaultMicMixAnalyzeSeconds
	}
	if req.MaxLagSeconds <= 0 {
		req.MaxLagSeconds = defaultMicMixMaxLagSeconds
	}

	outputDir := strings.TrimSpace(req.OutputDir)
	if outputDir == "" {
		outputDir = defaultMicMixOutputDir(paths)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return micMixResponse{}, err
	}
	outputPath := filepath.Join(outputDir, "mic_master.wav")
	planPath := filepath.Join(outputDir, "mic_mix_plan.json")

	plan, err := a.buildMicMixPlan(paths, outputPath, req.AnalyzeSeconds, req.MaxLagSeconds)
	if err != nil {
		result := micMixResponse{
			OutputPath:     outputPath,
			PlanPath:       planPath,
			MixMode:        "aligned-smart-mic-mix",
			Status:         "failed",
			Error:          err.Error(),
			GeneratedAt:    time.Now().Format(time.RFC3339),
			AnalysisWindow: micMixAnalysisWindow(req.AnalyzeSeconds, req.MaxLagSeconds),
		}
		_ = writeMicMixPlan(planPath, result)
		return result, err
	}
	defer func() {
		for _, cleanup := range plan.CleanupInputs {
			cleanup()
		}
		if plan.CleanupOutput != nil {
			plan.CleanupOutput()
		}
		if plan.CleanupFilterFile != nil {
			plan.CleanupFilterFile()
		}
	}()

	if err := os.WriteFile(plan.FilterScriptPath, []byte(plan.FilterGraph), 0600); err != nil {
		return plan.Response, err
	}
	plan.Response.Status = "running"
	plan.Response.GeneratedAt = time.Now().Format(time.RFC3339)
	plan.Response.FilterGraph = plan.FilterGraph
	if err := writeMicMixPlan(planPath, plan.Response); err != nil {
		return plan.Response, err
	}

	start := time.Now()
	if err := a.runFFmpegCommand(a.ffmpegPath, plan.Args, plan.Response.Duration, nil); err != nil {
		plan.Response.Status = "failed"
		plan.Response.Error = err.Error()
		cleanupFailedMulticamOutput(outputPath)
		_ = writeMicMixPlan(planPath, plan.Response)
		return plan.Response, err
	}
	if err := plan.FinalizeOutput(); err != nil {
		plan.Response.Status = "failed"
		plan.Response.Error = err.Error()
		_ = writeMicMixPlan(planPath, plan.Response)
		return plan.Response, err
	}
	plan.Response.Status = "completed"
	plan.Response.DurationText = time.Since(start).String()
	plan.Response.Error = ""
	if err := writeMicMixPlan(planPath, plan.Response); err != nil {
		return plan.Response, err
	}
	return plan.Response, nil
}

func (a *App) buildMicMixPlan(paths []string, outputPath string, analyzeSeconds, maxLagSeconds float64) (micMixBuildPlan, error) {
	stagingRoot := ensureOutputStagingRoot(filepath.Dir(outputPath))
	stagedInputs := make([]string, 0, len(paths))
	cleanups := make([]func(), 0, len(paths))
	cleanupInputs := func() {
		for _, cleanup := range cleanups {
			cleanup()
		}
	}
	for _, path := range paths {
		staged, cleanup, err := stageInputPathForWindowsInDir(path, stagingRoot)
		if err != nil {
			cleanupInputs()
			return micMixBuildPlan{}, err
		}
		stagedInputs = append(stagedInputs, staged)
		cleanups = append(cleanups, cleanup)
	}

	durations := make([]float64, len(paths))
	scores := make([]float64, len(paths))
	for index, path := range paths {
		duration, err := a.probeDuration(stagedInputs[index])
		if err != nil {
			cleanupInputs()
			return micMixBuildPlan{}, fmt.Errorf("ffprobe microphone %s: %w", path, err)
		}
		if duration <= 1 {
			cleanupInputs()
			return micMixBuildPlan{}, fmt.Errorf("microphone audio is too short: %s", path)
		}
		durations[index] = duration
		if env, err := a.extractLegacyEnvelopeRange(stagedInputs[index], 0, math.Min(duration, math.Min(analyzeSeconds, 60))); err == nil {
			scores[index] = envelopeEnergy(env)
		}
	}
	referenceIndex := chooseMicMixReference(durations, scores)
	referencePath := paths[referenceIndex]
	referenceStagedPath := stagedInputs[referenceIndex]

	tracks := make([]micMixTrackPlan, len(paths))
	warnings := []string{}
	minDelay := 0.0
	for index, path := range paths {
		track := micMixTrackPlan{
			Index:      index + 1,
			Label:      fmt.Sprintf("Mic %d", index+1),
			Path:       path,
			Duration:   round(durations[index], 3),
			Confidence: 1,
			Reference:  index == referenceIndex,
		}
		if index != referenceIndex {
			metrics, err := a.analyzeAudioSync(referenceStagedPath, stagedInputs[index], analyzeSeconds, maxLagSeconds)
			if err != nil {
				cleanupInputs()
				return micMixBuildPlan{}, fmt.Errorf("sync microphone %s: %w", path, err)
			}
			track.DelaySeconds = round(metrics.DelaySeconds, 3)
			track.Confidence = round(metrics.Confidence, 3)
			if track.Confidence < minMicMixConfidence {
				cleanupInputs()
				return micMixBuildPlan{}, fmt.Errorf("microphone %s has unreliable sync confidence %.3f", path, track.Confidence)
			}
			if track.Confidence < warnMicMixConfidence {
				track.Warning = fmt.Sprintf("low microphone sync confidence %.3f; inspect mic mix", track.Confidence)
				warnings = append(warnings, fmt.Sprintf("%s: %s", path, track.Warning))
			}
		}
		if track.DelaySeconds < minDelay {
			minDelay = track.DelaySeconds
		}
		tracks[index] = track
	}

	mixDuration := normalizeMicMixTimeline(tracks, minDelay)
	sort.SliceStable(tracks, func(i, j int) bool {
		return tracks[i].Index < tracks[j].Index
	})

	stagedOutput, finalizeOutput, cleanupOutput, err := stageAtomicMulticamOutputPath(outputPath, stagingRoot)
	if err != nil {
		cleanupInputs()
		return micMixBuildPlan{}, err
	}
	filterScriptPath, cleanupFilter, err := newMulticamFilterScriptPath(stagedOutput)
	if err != nil {
		cleanupOutput()
		cleanupInputs()
		return micMixBuildPlan{}, err
	}

	filterGraph := buildMicMixFilterGraph(tracks)
	args := []string{"-y", "-nostdin"}
	for _, path := range stagedInputs {
		args = append(args, "-i", path)
	}
	args = append(args,
		"-filter_complex_script", filterScriptPath,
		"-map", "[mix]",
		"-vn",
		"-ar", "48000",
		"-ac", "2",
		"-c:a", "pcm_s24le",
		"-progress", "pipe:1",
		"-nostats",
		stagedOutput,
	)

	response := micMixResponse{
		OutputPath:     outputPath,
		PlanPath:       filepath.Join(filepath.Dir(outputPath), "mic_mix_plan.json"),
		Command:        shellJoin(append([]string{a.ffmpegPath}, args...)),
		Duration:       round(mixDuration, 3),
		ReferencePath:  referencePath,
		MixMode:        "aligned-smart-mic-mix",
		Status:         "planned",
		Warnings:       warnings,
		Mics:           tracks,
		FilterGraph:    filterGraph,
		GeneratedAt:    time.Now().Format(time.RFC3339),
		AnalysisWindow: micMixAnalysisWindow(analyzeSeconds, maxLagSeconds),
	}
	return micMixBuildPlan{
		Response:          response,
		Args:              args,
		FilterGraph:       filterGraph,
		OriginalPaths:     paths,
		StagedInputPaths:  stagedInputs,
		StagedOutputPath:  stagedOutput,
		FilterScriptPath:  filterScriptPath,
		FinalizeOutput:    finalizeOutput,
		CleanupOutput:     cleanupOutput,
		CleanupInputs:     cleanups,
		CleanupFilterFile: cleanupFilter,
	}, nil
}

func (a *App) analyzeAudioSync(referencePath, candidatePath string, analyzeSeconds, maxLagSeconds float64) (audioSyncMetrics, error) {
	referenceDuration, err := a.probeDuration(referencePath)
	if err != nil {
		return audioSyncMetrics{}, err
	}
	candidateDuration, err := a.probeDuration(candidatePath)
	if err != nil {
		return audioSyncMetrics{}, err
	}
	window := math.Min(analyzeSeconds+maxLagSeconds, math.Max(analyzeSeconds, 30))
	referenceWindow := math.Min(referenceDuration, window)
	candidateWindow := math.Min(candidateDuration, window)
	if referenceWindow <= 1 || candidateWindow <= 1 {
		return audioSyncMetrics{}, errors.New("microphone files are too short for sync analysis")
	}

	referenceEnv, err := a.extractLegacyEnvelopeRange(referencePath, 0, referenceWindow)
	if err != nil {
		return audioSyncMetrics{}, err
	}
	candidateEnv, err := a.extractLegacyEnvelopeRange(candidatePath, 0, candidateWindow)
	if err != nil {
		return audioSyncMetrics{}, err
	}
	delay := findLegacyDelay(referenceEnv, candidateEnv)
	if maxLagSeconds > 0 && math.Abs(delay) > maxLagSeconds {
		return audioSyncMetrics{}, fmt.Errorf("detected microphone offset %.3fs exceeds max lag %.3fs", delay, maxLagSeconds)
	}
	confidence := correlationAtDelay(referenceEnv, candidateEnv, int(math.Round(delay*100)))
	return audioSyncMetrics{
		DelaySeconds: round(delay, 3),
		Confidence:   round(confidence, 3),
		Duration:     candidateDuration,
	}, nil
}

func buildMicMixFilterGraph(tracks []micMixTrackPlan) string {
	parts := make([]string, 0, len(tracks)+1)
	labels := make([]string, 0, len(tracks))
	trackGain := 1.0
	if len(tracks) > 1 {
		trackGain = 1 / math.Sqrt(float64(len(tracks)))
	}
	for index, track := range tracks {
		label := fmt.Sprintf("m%d", index)
		delayMS := int(math.Round(track.OffsetSeconds * 1000))
		chain := fmt.Sprintf(
			"[%d:a]aformat=sample_fmts=fltp:sample_rates=48000:channel_layouts=mono,highpass=f=80,loudnorm=I=-18:TP=-2:LRA=11,acompressor=threshold=0.08:ratio=3:attack=5:release=120:makeup=2,agate=threshold=0.015:ratio=2:attack=5:release=160,volume=%s,asetpts=PTS-STARTPTS",
			index,
			trimFloat(trackGain, 6),
		)
		if delayMS > 0 {
			chain += fmt.Sprintf(",adelay=%d:all=1", delayMS)
		}
		chain += fmt.Sprintf("[%s]", label)
		parts = append(parts, chain)
		labels = append(labels, fmt.Sprintf("[%s]", label))
	}
	parts = append(parts, fmt.Sprintf("%samix=inputs=%d:duration=longest:dropout_transition=0:normalize=0,dynaudnorm=f=150:g=7,alimiter=limit=0.95[mix]", strings.Join(labels, ""), len(labels)))
	return strings.Join(parts, ";")
}

func normalizeMicMixTimeline(tracks []micMixTrackPlan, minDelay float64) float64 {
	mixDuration := 0.0
	for index := range tracks {
		tracks[index].OffsetSeconds = round(tracks[index].DelaySeconds-minDelay, 3)
		if end := tracks[index].OffsetSeconds + tracks[index].Duration; end > mixDuration {
			mixDuration = end
		}
	}
	return round(mixDuration, 3)
}

func chooseMicMixReference(durations, scores []float64) int {
	best := 0
	for index := range durations {
		if durations[index] > durations[best]+1 {
			best = index
			continue
		}
		if math.Abs(durations[index]-durations[best]) <= 1 && scores[index] > scores[best] {
			best = index
		}
	}
	return best
}

func correlationAtDelay(reference, candidate []float64, delayBins int) float64 {
	if len(reference) == 0 || len(candidate) == 0 {
		return 0
	}
	refStart := 0
	candStart := 0
	if delayBins >= 0 {
		refStart = delayBins
	} else {
		candStart = -delayBins
	}
	overlap := minInt(len(reference)-refStart, len(candidate)-candStart)
	if overlap <= 8 {
		return 0
	}
	ref := append([]float64(nil), reference[refStart:refStart+overlap]...)
	cand := append([]float64(nil), candidate[candStart:candStart+overlap]...)
	normalizeInPlace(ref)
	normalizeInPlace(cand)
	var sum float64
	for i := 0; i < overlap; i++ {
		sum += ref[i] * cand[i]
	}
	score := sum / float64(overlap)
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func envelopeEnergy(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, value := range values {
		sum += value * value
	}
	return math.Sqrt(sum / float64(len(values)))
}

func uniqueNonEmptyPaths(paths []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		key := normalizeComparableFilePath(path)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, path)
	}
	return result
}

func defaultMicMixOutputDir(paths []string) string {
	if len(paths) == 0 {
		return "audio_mix"
	}
	dir := filepath.Dir(paths[0])
	candidates := []string{dir, filepath.Dir(dir)}
	for _, candidate := range candidates {
		if candidate == "" || candidate == "." {
			continue
		}
		if hasLikelyCameraFolder(candidate) {
			return filepath.Join(candidate, "audio_mix")
		}
	}
	return filepath.Join(dir, "audio_mix")
}

func hasLikelyCameraFolder(root string) bool {
	names := []string{"Cam_1", "Cam1", "Camera_1", "Camera1", "cam_1", "cam1", "Cam_2", "Cam2", "Camera_2", "Camera2", "cam_2", "cam2"}
	for _, name := range names {
		info, err := os.Stat(filepath.Join(root, name))
		if err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func writeMicMixPlan(path string, result micMixResponse) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func micMixAnalysisWindow(analyzeSeconds, maxLagSeconds float64) map[string]float64 {
	return map[string]float64{
		"analyzeSeconds": round(analyzeSeconds, 3),
		"maxLagSeconds":  round(maxLagSeconds, 3),
	}
}
