package core

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Ejecuta la funcion de limpiesa de apt
func ExecCommands() {
	for _, com := range Commands {
		cmd := exec.Command(com[0], com[1:]...)
		_, err := cmd.CombinedOutput()

		if err != nil {
			LogError(err)
		}
	}
}

// Compara que dos structuras de tiempo y determina si (t1) tiene una diferencia de (d) con (t2)
func DaysDiff(t1, t2 time.Time, d int) bool {
	diff := t1.Sub(t2)
	if diff < 0 {
		diff = -diff
	}

	return diff.Hours() >= float64(d*24)
}

// Toma todos los archivos que sean igual o mayor que i en su ultima modificacion
func GetFile(path string, i int) []string {
	if strings.Contains(path, "~/.") {
		path = filepath.Join("/home", os.Getenv("SUDO_USER"), path[1:])
	}

	var fls []string
	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			f, err := d.Info()
			if err != nil {
				return err
			}

			if DaysDiff(f.ModTime(), time.Now(), i) {
				TotalSize += f.Size()
				fls = append(fls, path)
			}
		}

		return nil
	})

	if err != nil {
		LogError(err)
	}

	return fls
}

func SizeToMG() float64 {
	return float64(TotalSize) / (1024 * 1024)
}

// Elimina todos los archivos de la lista
func DeleteAll() {
	for _, file := range Files {
		if err := os.Remove(file); err != nil {
			LogError(err)
		}
	}
}
