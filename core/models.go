package core

// Global configuration variables
var (
	PathList     map[string][]string = make(map[string][]string)
	FileAgeLimit int                 = 7
	RootDir      string
	ConfigPath   string
	LogsDir      string
)

// MetaData holds file list and size information for a directory
type MetaData struct {
	Files     []string `json:"files"`
	TotalSize int64    `json:"total-size"`
}

// ScanSummary represents aggregated scan results across all paths
type ScanSummary struct {
	Meta       map[string]MetaData `json:"meta"`
	TotalFiles int                 `json:"total-files"`
	TotalSize  int64               `json:"total-size"`
}
