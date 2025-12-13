package core

import (
	"fmt"
	"os"
	"path/filepath"
)

// Init initializes the application paths and configuration
func Init() {
	// Set up working paths
	binaryPath, err := os.Executable()
	if err != nil {
		LogError(err)
	}
	RootDir = filepath.Dir(filepath.Dir(binaryPath))
	ConfigPath = filepath.Join(RootDir, "config.json")
	LogsDir = filepath.Join(RootDir, "logs")

	// Set default PathList content
	PathList = map[string][]string{
		"/var/log": {"*"},
		"/tmp":     {"*"},
		"/var/tmp": {"*"},
	}

	PathList[ExpandHome("~/.cache")] = []string{"*"}
	PathList[ExpandHome("~/.local/share/Trash")] = []string{"*"}
	PathList[LogsDir] = []string{"*"}

	// Load configuration from JSON if exists
	if _, err := os.Stat(ConfigPath); err == nil {
		config := LoadConfig()
		FileAgeLimit = config.FileAgeLimit
	}
}

// GetData orchestrates file scanning across all configured paths
func GetData() *ScanSummary {
	var summary ScanSummary
	summary.Meta = make(map[string]MetaData)
	
	for path, filters := range PathList {
		ScanFiles(path, filters, &summary)
	}

	fmt.Printf("Se encontraron %.2f MB en %d archivos para eliminar.\n", SizeToMB(summary.TotalSize), summary.TotalFiles)
	return &summary
}

// Help displays usage information
func Help() {
	fmt.Print(
		"cln es una herramienta CLI diseñada para automatizar la limpieza de archivos basándose en su antigüedad. Está enfocada en simplificar el mantenimiento del sistema, eliminando archivos obsoletos dentro de rutas como logs, cache y directorios definidos por el usuario. \n\n",
		"   cln -c\tCrea el archivo config.json en la carpeta del (CLI).\n",
		"   cln -s\tMueve todo el contenido que va a ser eliminado a una carpeta temporal.\n",
		"   cln -r\tInicia el proceso de limpieza.\n\n",
	)
}
