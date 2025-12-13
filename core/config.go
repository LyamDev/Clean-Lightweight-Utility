package core

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

// Config represents the application configuration structure
type Config struct {
	FileAgeLimit int                 `json:"fileagelimits"`
	Paths        map[string][]string `json:"paths"`
}

// Validate validates and populates the PathList from configuration
func (cfg *Config) Validate() {
	for path, filters := range cfg.Paths {
		if len(path) == 0 {
			LogError("La ruta esta vacia.")
			continue
		}

		if _, err := os.Stat(path); err != nil {
			LogError(err)
			continue
		}

		filters = ValidateFilter(filters)
		if len(filters) == 0 {
			LogError("La ruta no contiene filtros.")
			continue
		}

		if strings.HasPrefix(path, "~") {
			path = ExpandHome(path)
		}

		PathList[path] = filters
	}
}

// LoadConfig loads configuration from JSON file
func LoadConfig() *Config {
	fileContent, err := os.ReadFile(ConfigPath)
	if err != nil {
		LogError(err)
	}

	var config Config
	if err = json.Unmarshal(fileContent, &config); err != nil {
		LogError(err)
	}

	return &config
}

// CreateConfigFile creates a default configuration file
func CreateConfigFile() {
	var config = Config{
		Paths: map[string][]string{
			"~/.MyFolder":  {"*"},
			"./MyFolder2": {"*"},
		},
		FileAgeLimit: FileAgeLimit,
	}

	if _, err := os.Stat(ConfigPath); err == nil {
		LogError("El archivo config.json ya existe en la carpeta del binario.\n")
		return
	}

	file, err := os.Create(ConfigPath)
	if err != nil {
		LogError(err)
		return
	}
	defer file.Close()

	content, err := json.MarshalIndent(config, "", "\t")
	if err != nil {
		LogError(err)
		return
	}

	_, err = file.Write(content)
	if err != nil {
		LogError(err)
	}
}

// ExpandHome expands paths that start with ~ or ~user
func ExpandHome(path string) string {
	// "~" or "~/..."
	if path == "~" || strings.HasPrefix(path, "~/") {
		// If in sudo context, try to get the original user's home
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			if userInfo, err := user.Lookup(sudoUser); err == nil && userInfo.HomeDir != "" {
				if path == "~" {
					return userInfo.HomeDir
				}
				return filepath.Join(userInfo.HomeDir, path[2:])
			}
		}
		// Fallback to current user
		if homeDir, err := os.UserHomeDir(); err == nil && homeDir != "" {
			if path == "~" {
				return homeDir
			}
			return filepath.Join(homeDir, path[2:])
		}
		// Last resort: HOME env variable
		if homeDir := os.Getenv("HOME"); homeDir != "" {
			if path == "~" {
				return homeDir
			}
			return filepath.Join(homeDir, path[2:])
		}
		return path
	}

	// "~user" or "~user/..."
	if strings.HasPrefix(path, "~") {
		trimmed := path[1:]
		parts := strings.SplitN(trimmed, string(os.PathSeparator), 2)
		username := parts[0]
		rest := ""
		if len(parts) == 2 {
			rest = parts[1]
		}
		if userInfo, err := user.Lookup(username); err == nil && userInfo.HomeDir != "" {
			if rest == "" {
				return userInfo.HomeDir
			}
			return filepath.Join(userInfo.HomeDir, rest)
		}
	}

	return path
}
