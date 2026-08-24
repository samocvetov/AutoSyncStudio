package studioapp

import (
	"path/filepath"
	"strings"
)

type flattenedMulticamPart struct {
	TrackIndex           int
	TrackSlot            int
	PartIndex            int
	FolderPath           string
	Path                 string
	SourceType           string
	Role                 string
	LeftSpeaker          string
	RightSpeaker         string
	ManualSpeakerMapping bool
}

func normalizeMulticamSourceType(sourceType string, slot int) string {
	value := strings.TrimSpace(strings.ToLower(sourceType))
	switch value {
	case "horizontal-dual", "standard":
		return value
	case "auto", "":
		if slot == 3 {
			return "horizontal-dual"
		}
		return "standard"
	default:
		return "standard"
	}
}

func flattenMulticamParts(cameraPaths []string, tracks []multicamCameraTrackRequest) []flattenedMulticamPart {
	parts := make([]flattenedMulticamPart, 0)
	if len(tracks) > 0 {
		for trackIndex, track := range tracks {
			slot := track.Slot
			if slot <= 0 {
				slot = trackIndex + 1
			}
			sourceType := normalizeMulticamSourceType(track.SourceType, slot)
			for partIndex, path := range track.Paths {
				path = strings.TrimSpace(path)
				if path == "" {
					continue
				}
				parts = append(parts, flattenedMulticamPart{
					TrackIndex:           trackIndex,
					TrackSlot:            slot,
					PartIndex:            partIndex + 1,
					FolderPath:           strings.TrimSpace(track.FolderPath),
					Path:                 path,
					SourceType:           sourceType,
					Role:                 roleForTrackSource(sourceType, strings.TrimSpace(track.LeftSpeaker)),
					LeftSpeaker:          defaultSpeakerSide(track.LeftSpeaker, "1"),
					RightSpeaker:         defaultSpeakerSide(track.RightSpeaker, "2"),
					ManualSpeakerMapping: track.ManualSpeakerMapping,
				})
			}
		}
		return parts
	}

	for index, path := range cameraPaths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		parts = append(parts, flattenedMulticamPart{
			TrackIndex: index,
			TrackSlot:  index + 1,
			PartIndex:  1,
			Path:       path,
			SourceType: "standard",
			Role:       "standard",
		})
	}
	return parts
}

func roleForTrackSource(sourceType, leftSpeaker string) string {
	if normalizeMulticamSourceType(sourceType, 0) != "horizontal-dual" {
		return "standard"
	}
	if strings.TrimSpace(leftSpeaker) == "1" {
		return "left-close"
	}
	return "right-close"
}

func defaultSpeakerSide(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func applyFlattenedMulticamParts(cameraPaths []string, tracks []multicamCameraTrackRequest) ([]string, []flattenedMulticamPart) {
	parts := flattenMulticamParts(cameraPaths, tracks)
	paths := make([]string, 0, len(parts))
	for _, part := range parts {
		paths = append(paths, part.Path)
	}
	return paths, parts
}

func partInfoForPath(path string, parts []flattenedMulticamPart, fallbackIndex int) flattenedMulticamPart {
	normalized := normalizeComparableFilePath(path)
	for _, part := range parts {
		if normalizeComparableFilePath(part.Path) == normalized {
			return part
		}
	}
	if fallbackIndex >= 0 && fallbackIndex < len(parts) {
		return parts[fallbackIndex]
	}
	return flattenedMulticamPart{
		TrackIndex: fallbackIndex,
		TrackSlot:  fallbackIndex + 1,
		PartIndex:  1,
		Path:       path,
		SourceType: "standard",
		Role:       "standard",
	}
}

func normalizeComparableFilePath(path string) string {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return ""
	}
	abs, err := filepath.Abs(cleaned)
	if err == nil {
		cleaned = abs
	}
	return strings.ToLower(filepath.Clean(cleaned))
}
