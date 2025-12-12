package core

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func ValidateFolder() (string, error) {
	abs, err := os.Executable()
	if err != nil {
		return "", err
	}

	execDir := filepath.Dir(abs)
	folder := filepath.Join(execDir, "logs")

	if info, err := os.Stat(folder); err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(folder, 0755); err != nil {
				return "", err
			}
		} else {
			return "", err
		}
	} else if !info.IsDir() {
		return "", fmt.Errorf("%s existe pero no es un directorio", folder)
	}

	return folder, nil
}

func GenerateLogName() (string, error) {
	currentDate := time.Now()
	dataName := currentDate.Format("2006-01-02")

	folder, err := ValidateFolder()
	if err != nil {
		return "", err
	}

	path := filepath.Join(folder, dataName+".log")

	return path, nil
}

func LogError(msg any) {
	file, err := GenerateLogName()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer f.Close()

	if e, ok := msg.(error); ok {
		msg = e.Error()
	}

	logLine := fmt.Sprint(
		"error: ",
		time.Now().Format("[2006-01-02 15:04:05]"),
		" - ",
		msg,
		"\n",
	)

	if _, err := f.WriteString(logLine); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
