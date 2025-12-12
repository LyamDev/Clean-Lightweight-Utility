package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Carga el archivo de configuracion
func LoadConfig() *ClnJSON {
	f, err := os.ReadFile("./config.json")
	if err != nil {
		LogError(err)
	}

	var d ClnJSON
	if err = json.Unmarshal(f, &d); err != nil {
		LogError(err)
	}

	return &d
}

// Crea El archivo de Configuracion por defecto
func CreateConfigFile() {
	var d = ClnJSON{
		Commands: [][]string{
			{"apt", "autoclean"},
		},
		Paths: []string{
			"~/.MyFolder",
			"./MyFolder2",
		},
		FileAgeLimits: FileAgeLimits,
	}

	abs, err := os.Executable()
	if err != nil {
		LogError(err)
	}

	execDir := filepath.Dir(abs)
	file := filepath.Join(execDir, "config.json")

	if _, err := os.Stat(file); err == nil {
		LogError("El archivo config.json ya existe en la carpeta del binario.\n")
		return
	}

	f, err := os.Create(file)
	if err != nil {
		LogError(err)
	}

	defer f.Close()

	cont, err := json.Marshal(d)
	if err != nil {
		LogError(err)
	}

	_, err = f.Write(cont)
	if err != nil {
		LogError(err)
	}
}

// Crea una nueva lista con todas las rutas que se ecuentra establecida por defecto
func ValidatePaths(paths []string) {
	for _, path := range paths {
		if strings.Contains(path, "~/.") {
			path = filepath.Join("/home", os.Getenv("SUDO_USER"), path[1:])
		}

		if _, err := os.Stat(path); err == nil {
			PathList = append(PathList, path)
		}
	}
}

func ValidateCommands(commands [][]string) {
	blackList := []string{
		"wget", "curl", "scp", "sftp", "nc", "ncat", "ssh", "telnet", "socat", "ftp",
		"useradd", "usermod", "userdel", "psswd", "crontab", "at", "sudo", "service", "mount", "umount", "lsmod", "insmod", "modprobe", "rmmod",
		"rm", "systemd", "systemctl",
	}

first:
	for _, cl := range commands {
		if len(cl) < 2 {
			LogError(fmt.Sprint("se esperaba una extructura con al menos 1 parametro. \n", "* ", cl))
			continue
		}

		for _, bl := range blackList {
			switch cl[0] {
			case bl:
				continue first
			case "apt":
				if cl[1] != "autoclean" && cl[1] != "autoremove" {
					continue first
				}
			}
		}

		commands = append(commands, cl)
	}
}
