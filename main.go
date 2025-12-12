package main

import (
	"cln/core"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Uso: cln -c | -s")
		os.Exit(0)
	}

	switch args[1] {
	case "-c":
		core.CreateConfigFile()
	case "-s":
		core.Start()
	default:
		core.Help()
	}
}
