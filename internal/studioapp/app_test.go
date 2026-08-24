package studioapp

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompileMulticamTimingStartsDelayedFirstPartAtSourceZero(t *testing.T) {
	cameras := []multicamAnalysis{{
		Source:    "cam1_part1.mp4",
		TrackSlot: 1,
		PartIndex: 1,
		Metrics: syncMetrics{
			DelaySeconds:  480,
			VideoDuration: 120,
		},
		Meta: videoStreamMeta{Duration: 120},
	}}
	shots := []shotSegment{{
		CameraIndex: 0,
		Start:       480,
		End:         500,
		MasterStart: 480,
		MasterEnd:   500,
	}}

	compiledShots, segments, total, audioStart, audioEnd, warnings := compileMulticamTiming(shots, cameras)

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if len(compiledShots) != 1 || len(segments) != 1 {
		t.Fatalf("expected one compiled shot and segment, got %d and %d", len(compiledShots), len(segments))
	}
	segment := segments[0].Summary
	assertNear(t, segment.SourceStart, 0, 0.001, "sourceStart")
	assertNear(t, segment.SourceEnd, 20, 0.001, "sourceEnd")
	assertNear(t, segment.MasterStart, 480, 0.001, "masterStart")
	assertNear(t, segment.MasterEnd, 500, 0.001, "masterEnd")
	assertNear(t, segment.TimelineStart, 0, 0.001, "timelineStart")
	assertNear(t, segment.TimelineEnd, 20, 0.001, "timelineEnd")
	assertNear(t, total, 20, 0.001, "total")
	assertNear(t, audioStart, 480, 0.001, "audioStart")
	assertNear(t, audioEnd, 500, 0.001, "audioEnd")
}

func TestAnalyzeMulticamPartMetricsMeasuredPartsAdvanceExpectedStart(t *testing.T) {
	app := &App{}
	expectedStartByTrack := map[int]float64{}
	measured := []multicamCameraResult{
		{
			TrackSlot:    1,
			PartIndex:    1,
			Path:         "cam1_part1.mp4",
			DelaySeconds: 0,
			Confidence:   0.9,
			Duration:     60,
		},
		{
			TrackSlot:    1,
			PartIndex:    2,
			Path:         "cam1_part2.mp4",
			DelaySeconds: 60,
			Confidence:   0.9,
			Duration:     60,
		},
	}

	first, reused, err := app.analyzeMulticamPartMetrics("cam1_part1.mp4", "master.wav", flattenedMulticamPart{
		TrackSlot: 1,
		PartIndex: 1,
	}, measured, expectedStartByTrack, 180, 12)
	if err != nil {
		t.Fatalf("part 1 metrics failed: %v", err)
	}
	if !reused {
		t.Fatal("expected part 1 measured metrics to be reused")
	}
	assertNear(t, first.DelaySeconds, 0, 0.001, "part1 delay")
	assertNear(t, expectedStartByTrack[1], 60, 0.001, "expected start after part1")

	second, reused, err := app.analyzeMulticamPartMetrics("cam1_part2.mp4", "master.wav", flattenedMulticamPart{
		TrackSlot: 1,
		PartIndex: 2,
	}, measured, expectedStartByTrack, 180, 12)
	if err != nil {
		t.Fatalf("part 2 metrics failed: %v", err)
	}
	if !reused {
		t.Fatal("expected part 2 measured metrics to be reused")
	}
	assertNear(t, second.DelaySeconds, 60, 0.001, "part2 delay")
	assertNear(t, expectedStartByTrack[1], 120, 0.001, "expected start after part2")
}

func TestSyncAnalysisAudioWindowUsesMaxLagForFirstPart(t *testing.T) {
	start, duration := syncAnalysisAudioWindow(2400, 180, 0, 900, false)

	assertNear(t, start, 0, 0.001, "audio window start")
	assertNear(t, duration, 1080, 0.001, "audio window duration")
}

func TestSyncDelayConsensusKeepsStableOffset(t *testing.T) {
	stepSec := 0.02
	delayBins := 5004
	candidate := syntheticSyncSignal(10000)
	reference := make([]float64, 20000)
	copy(reference[delayBins:], candidate)

	delay, confidence, warning, _ := validateSyncDelayConsensus(reference, candidate, 0, float64(delayBins)*stepSec, stepSec)

	if warning != "" {
		t.Fatalf("unexpected warning: %s", warning)
	}
	assertNear(t, delay, float64(delayBins)*stepSec, 0.001, "delay")
	assertNear(t, confidence, 0.92, 0.001, "confidence")
}

func TestSyncDelayConsensusWarnsOnUnstableOffset(t *testing.T) {
	stepSec := 0.02
	candidate := syntheticSyncSignal(10000)
	reference := make([]float64, 30000)
	copy(reference[1000:1000+3000], candidate[:3000])
	copy(reference[5004+3000:5004+6500], candidate[3000:6500])
	copy(reference[9000+6500:9000+10000], candidate[6500:])

	_, confidence, warning, _ := validateSyncDelayConsensus(reference, candidate, 0, 100, stepSec)

	if warning == "" {
		t.Fatal("expected unstable sync warning")
	}
	if confidence > 0.62 {
		t.Fatalf("expected low confidence for unstable match, got %.3f", confidence)
	}
}

func TestSyncDelayConsensusReplacesUnsupportedInitialOffset(t *testing.T) {
	stepSec := 0.02
	candidate := syntheticSyncSignal(10000)
	reference := make([]float64, 35000)
	copy(reference[24000:], candidate)

	delay, confidence, warning, refined := validateSyncDelayConsensus(reference, candidate, 0, 194.080, stepSec)

	if !refined {
		t.Fatal("expected unsupported initial offset to be replaced")
	}
	if warning == "" || !strings.Contains(warning, "replaced") {
		t.Fatalf("expected replacement warning, got %q", warning)
	}
	if math.Abs(delay-194.080) <= 8 {
		t.Fatalf("expected replacement away from unsupported initial offset, got %.3f", delay)
	}
	assertNear(t, confidence, 0.62, 0.001, "confidence")
}

func TestPreviewWindowStartsAtFirstAvailableCoverage(t *testing.T) {
	analyses := []multicamAnalysis{
		{
			Source:    "A_0642.MP4",
			TrackSlot: 1,
			PartIndex: 1,
			Metrics: syncMetrics{
				DelaySeconds:  498.548,
				VideoDuration: 2043.36,
			},
			Meta: videoStreamMeta{Duration: 2043.36},
		},
		{
			Source:    "B_0089.MP4",
			TrackSlot: 2,
			PartIndex: 1,
			Metrics: syncMetrics{
				DelaySeconds:  481.342,
				VideoDuration: 1998.72,
			},
			Meta: videoStreamMeta{Duration: 1998.72},
		},
	}

	start, end, boundary, warnings := resolveMulticamPreviewWindow(multicamRenderRequest{
		PreviewSeconds: 300,
		PreviewMode:    "300",
	}, analyses, 3711.372)

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	assertNear(t, start, 481.342, 0.001, "preview start")
	assertNear(t, end, 781.342, 0.001, "preview end")
	assertNear(t, boundary, 0, 0.001, "boundary")
}

func TestNormalizeMulticamPartChainDoesNotRewriteDiscontinuousFirstPart(t *testing.T) {
	results := []multicamCameraResult{
		{
			TrackSlot:     1,
			PartIndex:     1,
			SourceType:    "standard",
			Path:          "A_0642.MP4",
			DelaySeconds:  194.080,
			DelayMs:       194080,
			Confidence:    0.92,
			Duration:      2043.36,
			CoverageStart: 194.080,
			CoverageEnd:   2237.440,
		},
		{
			TrackSlot:     1,
			PartIndex:     2,
			SourceType:    "standard",
			Path:          "A_0643.MP4",
			DelaySeconds:  2541.908,
			DelayMs:       2541908,
			Confidence:    0.92,
			Duration:      1154.88,
			CoverageStart: 2541.908,
			CoverageEnd:   3696.788,
		},
		{
			TrackSlot:     2,
			PartIndex:     1,
			SourceType:    "standard",
			Path:          "B_0089.MP4",
			DelaySeconds:  481.342,
			DelayMs:       481342,
			Confidence:    0.92,
			Duration:      1998.72,
			CoverageStart: 481.342,
			CoverageEnd:   2480.062,
		},
		{
			TrackSlot:     2,
			PartIndex:     2,
			SourceType:    "standard",
			Path:          "B_0090.MP4",
			DelaySeconds:  2481.612,
			DelayMs:       2481612,
			Confidence:    0.92,
			Duration:      1229.76,
			CoverageStart: 2481.612,
			CoverageEnd:   3711.372,
		},
	}

	normalized := normalizeMulticamPartChainResults(results)

	assertNear(t, normalized[0].DelaySeconds, 194.080, 0.001, "cam1 part1 measured delay remains")
	assertNear(t, normalized[0].CoverageStart, 194.080, 0.001, "cam1 part1 coverage start remains")
	assertNear(t, normalized[0].CoverageEnd, 2237.440, 0.001, "cam1 part1 coverage end remains")
	assertNear(t, normalized[2].DelaySeconds, 481.342, 0.001, "cam2 part1 delay remains")
}

func TestMulticamPartChainWarningsReportsDiscontinuousParts(t *testing.T) {
	analyses := []multicamAnalysis{
		{
			Source:     "A_0642.MP4",
			TrackSlot:  1,
			PartIndex:  1,
			SourceType: "standard",
			Metrics: syncMetrics{
				DelaySeconds:  194.080,
				VideoDuration: 2043.36,
			},
			Meta: videoStreamMeta{Duration: 2043.36},
		},
		{
			Source:     "A_0643.MP4",
			TrackSlot:  1,
			PartIndex:  2,
			SourceType: "standard",
			Metrics: syncMetrics{
				DelaySeconds:  2541.908,
				VideoDuration: 1154.88,
			},
			Meta: videoStreamMeta{Duration: 1154.88},
		},
	}

	warnings := multicamPartChainWarnings(analyses)

	if len(warnings) != 1 {
		t.Fatalf("expected one discontinuity warning, got %v", warnings)
	}
	if !strings.Contains(warnings[0], "304.468") {
		t.Fatalf("expected gap duration in warning, got %q", warnings[0])
	}
}

func TestPreviewWindowSingleCameraFallsBackToFirstAvailable(t *testing.T) {
	analyses := []multicamAnalysis{{
		Source:    "A_0642.MP4",
		TrackSlot: 1,
		PartIndex: 1,
		Metrics: syncMetrics{
			DelaySeconds:  194.080,
			VideoDuration: 2043.36,
		},
		Meta: videoStreamMeta{Duration: 2043.36},
	}}

	start, end, _, warnings := resolveMulticamPreviewWindow(multicamRenderRequest{
		PreviewSeconds: 300,
		PreviewMode:    "300",
	}, analyses, 2400)

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	assertNear(t, start, 194.080, 0.001, "preview start")
	assertNear(t, end, 494.080, 0.001, "preview end")
}

func TestPreviewWindowNonOverlappingBaseCamerasStartsAtFirstAvailable(t *testing.T) {
	analyses := []multicamAnalysis{
		{
			Source:    "cam1.mp4",
			TrackSlot: 1,
			Metrics: syncMetrics{
				DelaySeconds:  100,
				VideoDuration: 50,
			},
			Meta: videoStreamMeta{Duration: 50},
		},
		{
			Source:    "cam2.mp4",
			TrackSlot: 2,
			Metrics: syncMetrics{
				DelaySeconds:  200,
				VideoDuration: 50,
			},
			Meta: videoStreamMeta{Duration: 50},
		},
	}

	start, end, _, warnings := resolveMulticamPreviewWindow(multicamRenderRequest{
		PreviewSeconds: 30,
		PreviewMode:    "300",
	}, analyses, 300)

	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	assertNear(t, start, 100, 0.001, "preview start")
	assertNear(t, end, 130, 0.001, "preview end")
}

func TestPreviewCutsWindowPreservesBoundaryMasterAndSourceTimes(t *testing.T) {
	analyses := []multicamAnalysis{
		{
			Source:    "cam1_part1.mp4",
			TrackSlot: 1,
			PartIndex: 1,
			Metrics: syncMetrics{
				DelaySeconds:  0,
				VideoDuration: 600,
			},
			Meta: videoStreamMeta{Duration: 600},
		},
		{
			Source:    "cam1_part2.mp4",
			TrackSlot: 1,
			PartIndex: 2,
			Metrics: syncMetrics{
				DelaySeconds:  600,
				VideoDuration: 600,
			},
			Meta: videoStreamMeta{Duration: 600},
		},
	}
	req := multicamRenderRequest{
		PreviewSeconds: 240,
		PreviewMode:    "cuts",
	}

	start, end, boundary, warnings := resolveMulticamPreviewWindow(req, analyses, 1200)
	if len(warnings) != 0 {
		t.Fatalf("unexpected preview warnings: %v", warnings)
	}
	assertNear(t, boundary, 600, 0.001, "boundary")
	assertNear(t, start, 480, 0.001, "preview start")
	assertNear(t, end, 720, 0.001, "preview end")

	shots := trimShotSegmentsToMasterWindow([]shotSegment{
		{CameraIndex: 0, Start: 0, End: 600},
		{CameraIndex: 1, Start: 600, End: 1200},
	}, start, end)
	if len(shots) != 2 {
		t.Fatalf("expected two preview shots around cut, got %d", len(shots))
	}
	normalized, _, _ := normalizeRenderableShots(analyses, shots, end, 0)
	_, segments, _, _, _, timingWarnings := compileMulticamTiming(normalized, analyses)
	if len(timingWarnings) != 0 {
		t.Fatalf("unexpected timing warnings: %v", timingWarnings)
	}
	if len(segments) != 2 {
		t.Fatalf("expected two compiled segments, got %d", len(segments))
	}
	first := segments[0].Summary
	second := segments[1].Summary
	assertNear(t, first.MasterStart, 480, 0.001, "first master start")
	assertNear(t, first.SourceStart, 480, 0.001, "first source start")
	assertNear(t, second.MasterStart, 600, 0.001, "second master start")
	assertNear(t, second.SourceStart, 0, 0.001, "second source start")
}

func TestSmartAIPreviewKeepsSpeakerShotPlanAfterTrimming(t *testing.T) {
	cameras := []multicamAnalysis{
		{
			TrackSlot: 1,
			Metrics: syncMetrics{
				DelaySeconds: 498.548,
			},
			Meta: videoStreamMeta{Duration: 2043.36},
		},
		{
			TrackSlot: 2,
			Metrics: syncMetrics{
				DelaySeconds: 481.342,
			},
			Meta: videoStreamMeta{Duration: 1998.72},
		},
	}
	utterances := []AssemblyUtterance{
		{Speaker: "A", Start: 498548, End: 560000},
	}

	shots := buildSpeakerShotPlan(cameras, utterances, 618.548, 0, 2.5)
	shots = trimShotSegmentsToMasterWindow(shots, 481.342, 618.548)
	normalized, _, _ := normalizeRenderableShots(cameras, shots, 618.548, 0)

	hasPrimaryUtteranceShot := false
	for _, shot := range normalized {
		if shot.CameraIndex == 0 && shot.MasterStart <= 498.548+0.001 && shot.MasterEnd >= 560-0.001 {
			hasPrimaryUtteranceShot = true
			break
		}
	}
	if !hasPrimaryUtteranceShot {
		t.Fatalf("expected Smart AI primary-camera utterance shot to survive preview trimming: %+v", normalized)
	}
}

func TestSpeakerShotPlanKeepsPrimarySpeakerOnPrimaryCamera(t *testing.T) {
	cam1Envelope := repeatedEnvelopeValue(24000, 0.1)
	cam2Envelope := repeatedEnvelopeValue(24000, 0.1)
	setEnvelopeRange(cam1Envelope, 0, 30, 5)
	setEnvelopeRange(cam1Envelope, 60, 120, 5)
	setEnvelopeRange(cam2Envelope, 30, 60, 5)
	cameras := []multicamAnalysis{
		{
			TrackSlot: 1,
			Metrics: syncMetrics{
				DelaySeconds: 0,
			},
			Meta:     videoStreamMeta{Duration: 120},
			Envelope: cam1Envelope,
		},
		{
			TrackSlot: 2,
			Metrics: syncMetrics{
				DelaySeconds: 0,
			},
			Meta:     videoStreamMeta{Duration: 120},
			Envelope: cam2Envelope,
		},
	}
	utterances := []AssemblyUtterance{
		{Speaker: "A", Start: 0, End: 30000},
		{Speaker: "B", Start: 30000, End: 60000},
		{Speaker: "A", Start: 60000, End: 120000},
	}

	shots := buildSpeakerShotPlan(cameras, utterances, 120, 0, 2.5)

	if len(shots) == 0 {
		t.Fatal("expected speaker shots")
	}
	if shots[0].CameraIndex != 0 {
		t.Fatalf("expected primary speaker to use camera 1 despite stronger camera 2 activity, got %+v", shots)
	}
	foundOtherSpeaker := false
	for _, shot := range shots {
		if shot.Start <= 30.001 && shot.End >= 59.999 && shot.CameraIndex == 1 {
			foundOtherSpeaker = true
			break
		}
	}
	if !foundOtherSpeaker {
		t.Fatalf("expected second speaker to use camera 2, got %+v", shots)
	}
}

func TestFullSmartAIAssemblyUsesUniqueInputsAndFilterScript(t *testing.T) {
	cameras := []multicamAnalysis{
		{Path: "cam1_part1.mp4", Source: "cam1_part1.mp4", TrackSlot: 1, PartIndex: 1},
		{Path: "cam2_part1.mp4", Source: "cam2_part1.mp4", TrackSlot: 2, PartIndex: 1},
	}
	segments := make([]compiledMulticamSegment, 217)
	for index := range segments {
		start := float64(index) * 10
		cameraIndex := index % 2
		segments[index] = compiledMulticamSegment{
			CameraIndex: cameraIndex,
			Summary: multicamRenderSegmentSummary{
				SourceStart: start,
				SourceEnd:   start + 10,
				MasterStart: start + 480,
				MasterEnd:   start + 490,
			},
		}
	}
	assembly, err := buildMulticamFFmpegAssembly(cameras, segments, "master.wav", "out.mp4", "filters.txt", videoStreamMeta{Width: 3840, Height: 2160}, "25", executionPlan{Mode: "cpu"}, 18, "veryfast")
	if err != nil {
		t.Fatalf("build assembly failed: %v", err)
	}
	if assembly.UniqueVideoInputs != 2 {
		t.Fatalf("unique inputs = %d, want 2", assembly.UniqueVideoInputs)
	}
	inputs := 0
	for _, arg := range assembly.Args {
		if arg == "-i" {
			inputs++
		}
	}
	if inputs != 3 {
		t.Fatalf("expected two camera inputs plus one master audio input, got %d", inputs)
	}
	command := shellJoin(append([]string{"ffmpeg"}, assembly.Args...))
	if len(command) >= 32767 {
		t.Fatalf("full render command is too long for Windows: %d characters", len(command))
	}
	if !strings.Contains(command, "'-filter_complex_script' 'filters.txt'") {
		t.Fatalf("expected filter script command, got %s", command)
	}
	if !strings.Contains(assembly.FilterGraph, "trim=start=") || !strings.Contains(assembly.FilterGraph, "atrim=start=") {
		t.Fatalf("expected segment trims in filter graph")
	}
}

func TestSpeakerMappingUsesLogicalTrackAcrossPartsWithoutTwoCameraCutaways(t *testing.T) {
	cameras := []multicamAnalysis{
		{TrackSlot: 1, PartIndex: 1, SourceType: "standard", Metrics: syncMetrics{DelaySeconds: 0}, Meta: videoStreamMeta{Duration: 60}, Envelope: repeatedEnvelopeValue(12000, 5)},
		{TrackSlot: 1, PartIndex: 2, SourceType: "standard", Metrics: syncMetrics{DelaySeconds: 60}, Meta: videoStreamMeta{Duration: 60}, Envelope: repeatedEnvelopeValue(12000, 5)},
		{TrackSlot: 2, PartIndex: 1, SourceType: "standard", Metrics: syncMetrics{DelaySeconds: 0}, Meta: videoStreamMeta{Duration: 60}, Envelope: repeatedEnvelopeValue(12000, 0.1)},
		{TrackSlot: 2, PartIndex: 2, SourceType: "standard", Metrics: syncMetrics{DelaySeconds: 60}, Meta: videoStreamMeta{Duration: 60}, Envelope: repeatedEnvelopeValue(12000, 0.1)},
	}
	utterances := []AssemblyUtterance{
		{Speaker: "A", Start: 0, End: 120000},
	}
	shots, _ := buildSpeakerShotPlanWithDiagnostics(cameras, utterances, 120, 0, 2.5)
	if len(shots) != 2 {
		t.Fatalf("expected one Cam1 part per covered range and no artificial cutaways, got %+v", shots)
	}
	if shots[0].CameraIndex != 0 || shots[1].CameraIndex != 1 {
		t.Fatalf("expected speaker A to stay on logical Cam1 across parts, got %+v", shots)
	}
}

func TestFailedRenderPlanIncludesErrorAndZeroOutputIsRemoved(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "multicam.mp4")
	if err := os.WriteFile(output, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cleanupFailedMulticamOutput(output)
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("expected zero-byte failed output removed, stat err=%v", err)
	}
	result := multicamRenderResult{
		OutputPath:         output,
		RenderStatus:       "failed",
		RenderError:        "Invalid argument\nConversion failed!",
		RenderAssemblyMode: "single-source-inputs-filter-script",
	}
	planPath, err := writeMulticamRenderPlan(result)
	if err != nil {
		t.Fatalf("write failed plan: %v", err)
	}
	var plan struct {
		Status string `json:"renderStatus"`
		Error  string `json:"renderError"`
		Mode   string `json:"renderAssemblyMode"`
	}
	data, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	if plan.Status != "failed" || !strings.Contains(plan.Error, "Invalid argument") || plan.Mode != "single-source-inputs-filter-script" {
		t.Fatalf("unexpected failed render diagnostics: %+v", plan)
	}
}

func TestMicMixReferencePrefersLongestThenSignal(t *testing.T) {
	if got := chooseMicMixReference([]float64{120, 240, 180}, []float64{10, 1, 20}); got != 1 {
		t.Fatalf("reference = %d, want longest mic index 1", got)
	}
	if got := chooseMicMixReference([]float64{120, 120.5, 119.8}, []float64{10, 30, 20}); got != 1 {
		t.Fatalf("reference = %d, want strongest near-equal mic index 1", got)
	}
}

func TestMicMixTimelineOffsetsStartAtEarliestMic(t *testing.T) {
	tracks := []micMixTrackPlan{
		{DelaySeconds: 0, Duration: 100},
		{DelaySeconds: -2.5, Duration: 90},
		{DelaySeconds: 4, Duration: 80},
	}
	duration := normalizeMicMixTimeline(tracks, -2.5)

	assertNear(t, tracks[0].OffsetSeconds, 2.5, 0.001, "reference offset")
	assertNear(t, tracks[1].OffsetSeconds, 0, 0.001, "early mic offset")
	assertNear(t, tracks[2].OffsetSeconds, 6.5, 0.001, "late mic offset")
	assertNear(t, duration, 102.5, 0.001, "mix duration")
}

func TestMicMixFilterGraphUsesAutomixProcessing(t *testing.T) {
	graph := buildMicMixFilterGraph([]micMixTrackPlan{
		{OffsetSeconds: 0, Duration: 10},
		{OffsetSeconds: 1.25, Duration: 10},
	})

	for _, expected := range []string{"highpass=f=80", "loudnorm=", "acompressor=", "agate=", "adelay=1250:all=1", "amix=inputs=2", "dynaudnorm=", "alimiter="} {
		if !strings.Contains(graph, expected) {
			t.Fatalf("expected filter graph to contain %q, got %s", expected, graph)
		}
	}
}

func TestFailedMicMixPlanIncludesError(t *testing.T) {
	dir := t.TempDir()
	planPath := filepath.Join(dir, "mic_mix_plan.json")
	result := micMixResponse{
		OutputPath: filepath.Join(dir, "mic_master.wav"),
		PlanPath:   planPath,
		Status:     "failed",
		Error:      "microphone mic2.wav has unreliable sync confidence 0.030",
		MixMode:    "aligned-smart-mic-mix",
	}
	if err := writeMicMixPlan(planPath, result); err != nil {
		t.Fatalf("write mic mix plan: %v", err)
	}
	var plan micMixResponse
	data, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	if plan.Status != "failed" || !strings.Contains(plan.Error, "unreliable sync") || plan.MixMode != "aligned-smart-mic-mix" {
		t.Fatalf("unexpected mic mix failed plan: %+v", plan)
	}
}

func TestPrepareMicMixCreatesMasterFromSyntheticMics(t *testing.T) {
	app := &App{ffmpegPath: findBinary("ffmpeg"), ffprobePath: findBinary("ffprobe")}
	if app.ffmpegPath == "" || app.ffprobePath == "" {
		t.Skip("ffmpeg/ffprobe unavailable")
	}
	dir := t.TempDir()
	mic1 := filepath.Join(dir, "mic1.wav")
	mic2 := filepath.Join(dir, "mic2.wav")
	cmd := exec.Command(app.ffmpegPath,
		"-y",
		"-f", "lavfi",
		"-i", "anoisesrc=d=8:c=white:r=48000:seed=123",
		"-filter_complex", "[0:a]asplit=2[a][b];[a]atrim=0:6,asetpts=PTS-STARTPTS[m1];[b]adelay=750:all=1,atrim=0:6,asetpts=PTS-STARTPTS[m2]",
		"-map", "[m1]",
		"-c:a", "pcm_s16le",
		mic1,
		"-map", "[m2]",
		"-c:a", "pcm_s16le",
		mic2,
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create synthetic mics: %v\n%s", err, output)
	}

	result, err := app.prepareMicMix(micMixRequest{
		AudioPaths:     []string{mic1, mic2},
		OutputDir:      filepath.Join(dir, "audio_mix"),
		AnalyzeSeconds: 5,
		MaxLagSeconds:  2,
	})
	if err != nil {
		t.Fatalf("prepare mic mix: %v", err)
	}
	if result.Status != "completed" {
		t.Fatalf("status = %q, want completed", result.Status)
	}
	if _, err := os.Stat(result.OutputPath); err != nil {
		t.Fatalf("expected mic master: %v", err)
	}
	if _, err := os.Stat(result.PlanPath); err != nil {
		t.Fatalf("expected mic mix plan: %v", err)
	}
	if len(result.Mics) != 2 {
		t.Fatalf("expected two mic plans, got %+v", result.Mics)
	}
	assertNear(t, result.Mics[1].DelaySeconds, 0.75, 0.08, "mic2 delay")
}

func assertNear(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %f, want %f +/- %f", label, got, want, tolerance)
	}
}

func syntheticSyncSignal(length int) []float64 {
	values := make([]float64, length)
	state := uint32(2166136261)
	for i := range values {
		state = state*1664525 + 1013904223
		noise := (float64(state>>8)/float64(1<<24))*2 - 1
		values[i] = noise
		if i%97 == 0 {
			values[i] += 3
		}
		if i%389 == 17 {
			values[i] -= 2.5
		}
	}
	return values
}

func repeatedEnvelopeValue(length int, value float64) []float64 {
	values := make([]float64, length)
	for i := range values {
		values[i] = value
	}
	return values
}

func setEnvelopeRange(values []float64, startSeconds, endSeconds, value float64) {
	stepSeconds := float64(fineWindowSamples) / float64(defaultSampleRate)
	start := int(startSeconds / stepSeconds)
	end := int(endSeconds / stepSeconds)
	if end > len(values) {
		end = len(values)
	}
	for index := start; index < end; index++ {
		values[index] = value
	}
}
