package main

import (
	"cln/core"
	"fmt"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Print("Se esperaban dos argumentos pero se recivieron menos.")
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
