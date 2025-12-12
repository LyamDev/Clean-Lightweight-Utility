package core

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func ValidateFolder() (string, error) {
	abs, _ := os.Executable()
	folder := filepath.Join(filepath.Base(abs), "logs")

	if _, err := os.Stat(folder); err != nil {
		err := os.Mkdir(folder, 0644)
		return "", err
	}

	return folder, nil
}

func GenerateLogName() (string, error) {
	currentDate := time.Now()
	dataName := currentDate.Format("25-10-03")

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
		fmt.Print(err)
	}

	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Print(err)
	}

	defer f.Close()

	if e, ok := msg.(error); ok {
		msg = e.Error()
	}

	logLine := fmt.Sprint(
		time.Now().Format("[25-10-04 - 12:09:34]"),
		" - ",
		msg,
		"\n",
	)

	f.WriteString(logLine)
}
