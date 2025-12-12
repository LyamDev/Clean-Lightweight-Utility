package core

import (
	"fmt"
	"os"
)

func Start() {
	if _, err := os.Stat("./config.json"); err == nil {
		data := LoadConfig()

		ValidatePaths(data.Paths)
		FileAgeLimits = data.FileAgeLimits

		if len(data.Commands) > 0 {
			ValidateCommands(data.Commands)
		}
	}

	for _, path := range PathList {
		fls := GetFile(path, FileAgeLimits)
		if len(fls) > 0 {
			Files = append(Files, fls...)
		}
	}

	fmt.Print("Se encontro un total de ", len(Files), " archivos que superan los ", FileAgeLimits, "dias de creados.\n")
	fmt.Print("Se liberara un total de ", SizeToMG(), " MG\n")

	ExecCommands()
	DeleteAll()
}

func Help() {
	fmt.Print(
		"cln:\n",
		"\tCrea el archivo config.json en la misma carpeta donde está el binario.\n",
		"\tcln -c\n\n",
		"\tInicia el proceso de limpieza usando las configuraciones del archivo JSON.\n",
		"\tcln -s\n",
	)
}
