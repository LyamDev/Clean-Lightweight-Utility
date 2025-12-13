package core

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ValidateLogFolder ensures the logs directory exists
func ValidateLogFolder() (string, error) {
	if info, err := os.Stat(LogsDir); err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(LogsDir, 0755); err != nil {
				return "", err
			}
		} else {
			return "", err
		}
	} else if !info.IsDir() {
		return "", fmt.Errorf("%s existe pero no es un directorio", LogsDir)
	}

	return LogsDir, nil
}

// GenerateLogName creates a log filename based on current date
func GenerateLogName() (string, error) {
	currentDate := time.Now()
	logFileName := currentDate.Format("2006-01-02")

	logFolder, err := ValidateLogFolder()
	if err != nil {
		return "", err
	}

	logPath := filepath.Join(logFolder, logFileName+".log")

	return logPath, nil
}

// LogError appends an error message to the current log file
func LogError(message any) {
	logFile, err := GenerateLogName()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer file.Close()

	if e, ok := message.(error); ok {
		message = e.Error()
	}

	logLine := fmt.Sprint(
		"error: ",
		time.Now().Format("[2006-01-02 15:04:05]"),
		" - ",
		message,
		"\n",
	)

	if _, err := file.WriteString(logLine); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
