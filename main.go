package main

import (
	"cln/core"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Print("Se esperaban dos argumentos pero se recivio 1.\n\n")
		core.Help()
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
