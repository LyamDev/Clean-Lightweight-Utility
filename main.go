package main

import (
	"cln/core"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Uso: cln -c | -s | -r | -h")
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
	default:
		core.Help()
	}
}
