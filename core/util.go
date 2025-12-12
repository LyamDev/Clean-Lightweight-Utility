package core

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

// Ejecuta la funcion de limpiesa de apt
func ExecCommands() {
	for _, com := range Commands {
		cmd := exec.Command(com[0], com[1:]...)
		out, err := cmd.CombinedOutput()

		if err != nil {
			LogError(fmt.Errorf("command %v failed: %v; output: %s", com, err, strings.TrimSpace(string(out))))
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

// expandHome expande rutas que comienzan con ~ o ~user
func expandHome(p string) string {
	// "~" o "~/..."
	if p == "~" || strings.HasPrefix(p, "~/") {
		// si estamos en contexto sudo, intentar la home del usuario original
		if su := os.Getenv("SUDO_USER"); su != "" {
			if u, err := user.Lookup(su); err == nil && u.HomeDir != "" {
				if p == "~" {
					return u.HomeDir
				}
				return filepath.Join(u.HomeDir, p[2:])
			}
		}
		// fallback al usuario actual
		if hd, err := os.UserHomeDir(); err == nil && hd != "" {
			if p == "~" {
				return hd
			}
			return filepath.Join(hd, p[2:])
		}
		// ultimo recurso: HOME env
		if hd := os.Getenv("HOME"); hd != "" {
			if p == "~" {
				return hd
			}
			return filepath.Join(hd, p[2:])
		}
		return p
	}

	// "~user" o "~user/..."
	if strings.HasPrefix(p, "~") {
		trim := p[1:]
		parts := strings.SplitN(trim, string(os.PathSeparator), 2)
		name := parts[0]
		rest := ""
		if len(parts) == 2 {
			rest = parts[1]
		}
		if u, err := user.Lookup(name); err == nil && u.HomeDir != "" {
			if rest == "" {
				return u.HomeDir
			}
			return filepath.Join(u.HomeDir, rest)
		}
	}

	return p
}

// Toma todos los archivos que sean igual o mayor que i en su ultima modificacion
func GetFile(path string, i int) []string {
	if strings.HasPrefix(path, "~") {
		path = expandHome(path)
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
