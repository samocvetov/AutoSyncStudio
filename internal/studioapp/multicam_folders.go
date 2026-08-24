package studioapp

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

type folderVideosRequest struct {
	FolderPath string `json:"folderPath"`
}

type folderVideosResponse struct {
	FolderPath string   `json:"folderPath"`
	Paths      []string `json:"paths"`
	Files      []string `json:"files"`
}

func validateExistingDirectory(path, field string) error {
	cleanPath := strings.TrimSpace(path)
	if cleanPath == "" {
		return errors.New(field + " is required")
	}
	info, err := os.Stat(cleanPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New(field + " must point to a folder")
	}
	return nil
}

func listMulticamFolderVideoPaths(folderPath string) ([]string, error) {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, err
	}

	type videoEntry struct {
		path    string
		name    string
		modTime time.Time
	}

	supported := map[string]bool{
		".mp4":  true,
		".mov":  true,
		".mxf":  true,
		".mkv":  true,
		".avi":  true,
		".mts":  true,
		".m2ts": true,
	}

	videos := make([]videoEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !supported[ext] {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		videos = append(videos, videoEntry{
			path:    filepath.Join(folderPath, entry.Name()),
			name:    entry.Name(),
			modTime: info.ModTime(),
		})
	}

	sort.Slice(videos, func(i, j int) bool {
		nameCompare := naturalCompare(videos[i].name, videos[j].name)
		if nameCompare != 0 {
			return nameCompare < 0
		}
		if !videos[i].modTime.Equal(videos[j].modTime) {
			return videos[i].modTime.Before(videos[j].modTime)
		}
		return strings.ToLower(videos[i].path) < strings.ToLower(videos[j].path)
	})

	paths := make([]string, 0, len(videos))
	for _, item := range videos {
		paths = append(paths, item.path)
	}
	return paths, nil
}

func naturalCompare(a, b string) int {
	ar := []rune(strings.ToLower(strings.TrimSpace(a)))
	br := []rune(strings.ToLower(strings.TrimSpace(b)))
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		ra, rb := ar[i], br[j]
		if unicode.IsDigit(ra) && unicode.IsDigit(rb) {
			startI, startJ := i, j
			for i < len(ar) && unicode.IsDigit(ar[i]) {
				i++
			}
			for j < len(br) && unicode.IsDigit(br[j]) {
				j++
			}
			na := strings.TrimLeft(string(ar[startI:i]), "0")
			nb := strings.TrimLeft(string(br[startJ:j]), "0")
			if na == "" {
				na = "0"
			}
			if nb == "" {
				nb = "0"
			}
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			originalA := string(ar[startI:i])
			originalB := string(br[startJ:j])
			if len(originalA) != len(originalB) {
				if len(originalA) < len(originalB) {
					return -1
				}
				return 1
			}
			continue
		}
		if ra != rb {
			if ra < rb {
				return -1
			}
			return 1
		}
		i++
		j++
	}
	if i == len(ar) && j == len(br) {
		return 0
	}
	if i == len(ar) {
		return -1
	}
	return 1
}
