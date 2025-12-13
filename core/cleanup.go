package core

import (
	"fmt"
	"os"
	"os/exec"
)

func DetectTools() []string {
	candidates := []string{"apt", "apt-get", "pacman", "dnf", "yum", "brew"}
	found := []string{}

	for _, name := range candidates {
		if _, err := exec.LookPath(name); err == nil {

			already := false
			for _, f := range found {
				if f == name {
					already = true
					break
				}
			}

			if !already {
				found = append(found, name)
			}
		}
	}
	return found
}

func commandsForTool(tool string) [][]string {
	switch tool {
	case "apt", "apt-get":
		return [][]string{
			{tool, "autoclean"},
			{tool, "autoremove", "-y"},
			{tool, "clean"},
		}
	case "pacman":
		return [][]string{
			{"pacman", "-Sc", "--noconfirm"},
		}
	case "dnf":
		return [][]string{
			{"dnf", "autoremove", "-y"},
			{"dnf", "clean", "all"},
		}
	case "yum":
		return [][]string{
			{"yum", "autoremove", "-y"},
			{"yum", "clean", "all"},
		}
	case "brew":
		return [][]string{
			{"brew", "cleanup"},
		}
	default:
		return nil
	}
}

func DetectAndCleanTools(apply bool) {
	tools := DetectTools()
	if len(tools) == 0 {
		fmt.Println("No se detectaron gestores de paquetes conocidos en el sistema.")
		return
	}

	fmt.Println("Detectados:", tools)

	for _, t := range tools {
		cmds := commandsForTool(t)
		if len(cmds) == 0 {
			fmt.Printf("No hay comandos configurados para: %s\n", t)
			continue
		}

		fmt.Printf("\n--- %s ---\n", t)
		for _, c := range cmds {
			if len(c) > 1 {
				fmt.Printf("Plan: %s %v\n", c[0], c[1:])
			} else {
				fmt.Printf("Plan: %s\n", c[0])
			}
		}

		if !apply {
			fmt.Println("Modo dry-run: no se ejecutarán comandos. Use la opción -T con permisos de root para aplicar.")
			continue
		}

		if os.Geteuid() != 0 {
			fmt.Printf("Se requieren permisos de root para ejecutar las acciones en %s. Vuelva a ejecutar con sudo o como root.\n", t)
			continue
		}

		for _, c := range cmds {
			fmt.Printf("Ejecutando: %s %v\n", c[0], c[1:])
			cmd := exec.Command(c[0], c[1:]...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				fmt.Printf("Error al ejecutar %s: %v\n", c[0], err)
			}
		}
	}
}
