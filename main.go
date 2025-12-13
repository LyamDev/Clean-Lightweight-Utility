package main

import (
	"cln/core"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Uso: cln -c | -s | -r | -h | -t | -T")
		os.Exit(0)
	}

	core.Init()

	switch args[1] {
	case "-c":
		core.CreateConfigFile()
	case "-s":
		summary := core.GetData()
		core.MoveToSandbox(summary)
	case "-r":
		summary := core.GetData()
		core.DeleteAll(summary)
	case "-t":
		// dry-run: mostrar qué comandos se ejecutarían
		core.DetectAndCleanTools(false)
	case "-T":
		// aplicar: ejecutar comandos (debe ejecutarse como root/sudo)
		core.DetectAndCleanTools(true)
	default:
		core.Help()
	}
}
