package core

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// MoveToSandbox moves all files from the scan summary to a temporary sandbox directory
func MoveToSandbox(summary *ScanSummary) {
	tempDir := filepath.Join("/tmp", "cln")
	if _, err := os.Stat(tempDir); err != nil {
		if err := os.Mkdir(tempDir, 0755); err != nil {
			LogError(err)
		}
	}

	filesDir := filepath.Join(tempDir, "files")
	if _, err := os.Stat(filesDir); err != nil {
		if err := os.Mkdir(filesDir, 0755); err != nil {
			LogError(err)
		}
	}

	for _, metadata := range summary.Meta {
		for _, filePath := range metadata.Files {
			err := MoveFile(filePath, filepath.Join(filesDir, filepath.Base(filePath)))
			if err != nil {
				LogError(err)
			}
		}
	}
}

// DeleteAll permanently removes all files from the scan summary
func DeleteAll(summary *ScanSummary) {
	for _, metadata := range summary.Meta {
		for _, filePath := range metadata.Files {
			if err := os.Remove(filePath); err != nil {
				LogError(err)
			}
		}
	}
}

// MoveFile moves a file from source to destination using copy-then-delete
func MoveFile(src, dst string) error {
	// Open source file
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	// Create destination file
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		_ = destFile.Close()
	}()

	// Copy content
	if _, err = io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	// Ensure data is written to disk
	if err = destFile.Sync(); err != nil {
		return err
	}

	// Remove source file
	return os.Remove(src)
}

// CreateSummaryFile exports the scan summary as a JSON file
func CreateSummaryFile(summary *ScanSummary, path string) {
	file, err := os.Create(path)
	if err != nil {
		LogError(err)
		return
	}
	defer file.Close()

	content, err := json.MarshalIndent(summary, "", "\t")
	if err != nil {
		LogError(err)
		return
	}

	_, err = file.Write(content)
	if err != nil {
		LogError(err)
	}
}
