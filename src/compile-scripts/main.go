package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	constants "dotfiles/src/constants"
	"dotfiles/src/helpers"
	"dotfiles/src/utils"

	"github.com/logrusorgru/aurora/v4"
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	outputDir := filepath.Join(cwd, ".local", "bin."+runtime.GOOS)
	isWorkstation := helpers.CurrentMachine(helpers.ReadMachines()).Workstation

	if err := os.RemoveAll(outputDir); err != nil {
		panic(err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		panic(err)
	}

	for _, sourceDir := range []string{
		filepath.Join(cwd, constants.SCRIPTS_SOURCE_DIR),
		filepath.Join(cwd, constants.DOTSYS_SCRIPTS_SOURCE_DIR),
	} {
		entries, err := os.ReadDir(sourceDir)
		if err != nil {
			panic(err)
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			entryName := entry.Name()
			scriptName := entryName
			if strings.HasSuffix(entryName, ".win") {
				if runtime.GOOS != "windows" {
					continue
				}
				scriptName = strings.TrimSuffix(entryName, ".win")
			} else if strings.HasSuffix(entryName, ".mac") {
				if runtime.GOOS != "darwin" {
					continue
				}
				scriptName = strings.TrimSuffix(entryName, ".mac")
			} else if strings.HasSuffix(entryName, ".workstation") {
				if !isWorkstation {
					continue
				}
				scriptName = strings.TrimSuffix(entryName, ".workstation")
			}

			if scriptName == "" {
				continue
			}

			aliasName := constants.BIN_SCRIPTS[scriptName].Exe
			if runtime.GOOS == "linux" && constants.BIN_SCRIPTS[scriptName].LinuxExe != "" {
				aliasName = constants.BIN_SCRIPTS[scriptName].LinuxExe
			}
			if aliasName != "" {
				buildScript(sourceDir, outputDir, entryName, aliasName)
			} else {
				buildScript(sourceDir, outputDir, entryName, scriptName)
			}
		}
	}

	if runtime.GOOS == "windows" {
		compileWSL()
	}
}

func compileWSL() {
	fmt.Println()
	fmt.Println(aurora.Blue("Compiling scripts for WSL"))
	cmd := exec.Command(
		"wsl.exe",
		"--distribution", "Ubuntu-26.04",
		"--user", "sayad",
		"--cd", "~",
		"--exec", "/bin/bash", "-lc",
		`cd "$HOME/.dotfiles" && "$HOME/.local/bin/mise" exec -- go run ./src/compile-scripts/main.go`,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println(aurora.Red("Failed to compile scripts for WSL: " + err.Error()))
	}
}

func buildScript(sourceDir string, outputDir string, entryName string, exe string) {
	sourcePath := filepath.Join(sourceDir, entryName)
	if !utils.IsFileExists(filepath.Join(sourcePath, "main.go")) {
		panic(fmt.Sprintf("Source file not found: %s", filepath.Join(sourcePath, "main.go")))
	}

	binName := exe
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}

	fmt.Println(aurora.Faint("> Building with Go: ").String() + entryName + aurora.Faint(" -> ").String() + binName)
	helpers.ExecNativeCommand([]string{"go", "build", "-o", filepath.Join(outputDir, binName), sourcePath})
}
