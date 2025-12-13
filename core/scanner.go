package core

import (
	"io/fs"
	"path/filepath"
	"strings"
	"time"
)

// ScanFiles walks through a directory and collects files matching the filters and age criteria
func ScanFiles(path string, filters []string, summary *ScanSummary) {
	var (
		files     []string
		totalSize int64
	)

	err := filepath.WalkDir(path, func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !entry.IsDir() {
			fileInfo, err := entry.Info()
			if err != nil {
				return err
			}

			if IsFileOld(fileInfo.ModTime(), time.Now(), FileAgeLimit) {
				if filters[0] != "*" {
					for _, filter := range filters {
						if strings.HasSuffix(filePath, filter) {
							files = append(files, filePath)
							totalSize += fileInfo.Size()
							break
						}
					}
				} else {
					files = append(files, filePath)
					totalSize += fileInfo.Size()
				}
			}
		}

		return nil
	})

	if err != nil {
		LogError(err)
	}

	// Initialize Meta map if nil
	if summary.Meta == nil {
		summary.Meta = make(map[string]MetaData)
	}

	summary.Meta[path] = MetaData{
		Files:     files,
		TotalSize: totalSize,
	}

	summary.TotalSize += totalSize
	summary.TotalFiles += len(files)
}

// IsFileOld checks if a file exceeds the age threshold
func IsFileOld(modTime, currentTime time.Time, days int) bool {
	diff := currentTime.Sub(modTime)
	if diff < 0 {
		diff = -diff
	}

	return diff.Hours() >= float64(days*24)
}

// ValidateFilter processes and validates file extension filters
func ValidateFilter(filters []string) []string {
	var validFilters []string
	for _, filter := range filters {
		if filter == "*" {
			return []string{"*"}
		}

		if filter == "" {
			continue
		}

		validFilters = append(validFilters, filter)
	}

	return validFilters
}

// SizeToMB converts bytes to megabytes
func SizeToMB(bytes int64) float64 {
	return float64(bytes) / (1024 * 1024)
}
