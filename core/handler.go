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
	fmt.Println("Uso: cln [opción]")
	fmt.Println("Opciones:")
	fmt.Println("  -c    Crear archivo de configuración")
	fmt.Println("  -s    Mover archivos detectados al sandbox")
	fmt.Println("  -r    Eliminar todo según resumen")
	fmt.Println("  -h    Mostrar esta ayuda")
	fmt.Println("  -t    Detectar gestores y mostrar comandos (modo dry-run, NO ejecuta)")
	fmt.Println("  -T    Detectar gestores y ejecutar comandos (aplicar, REQUIERE root/sudo)")
	fmt.Println()
	fmt.Println("Ejemplos:")
	fmt.Println("  cln -t         Mostrar qué acciones se ejecutarían (recomendado primero)")
	fmt.Println("  sudo cln -T    Ejecutar acciones de limpieza (usar con precaución)")
}
