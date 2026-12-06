package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	helpers "dotfiles/src/helpers"
	"dotfiles/src/helpers/opencode"
	"dotfiles/src/helpers/symlink"
	"dotfiles/src/utils"

	"github.com/logrusorgru/aurora/v4"
)

func main() {
	// Linux targets all live in $HOME; sudo would reset HOME to /root
	if runtime.GOOS != "linux" {
		helpers.EnsureAdminExecution()
	}
	if err := helpers.ValidateInvokingUser(); err != nil {
		fmt.Println(aurora.Red("UNEXPECTED: " + err.Error()))
		os.Exit(1)
	}

	symlinkConfigs := symlink.ReadConfigs(symlink.ReadConfigsOptions{
		SyncGithubSkills: true,
	})
	if len(symlinkConfigs) == 0 {
		fmt.Println("No symlink configurations found.")
		os.Exit(1)
	}

	newlyCreatedFiles := []string{}
	allUpToDate := true

	for _, config := range symlinkConfigs {
		sourcePath := helpers.ResolvePath(config.Source)
		lines := []string{}

		if config.Create != "" && !utils.IsFileExists(sourcePath) {
			if helpers.CreateSource(sourcePath, config.Create, config.InheritPerm) == nil {
				lines = append(lines, fmt.Sprint(aurora.Green("+"), " ", aurora.Faint(config.Create)))
			}
		}

		if config.Expanded {
			for _, target := range slices.Concat(config.LinkTargets, config.CopyTargets) {
				targetDir := filepath.Dir(helpers.ResolvePath(target))
				info, err := os.Lstat(targetDir)
				if err == nil && info.Mode()&os.ModeSymlink != 0 {
					if err := os.Remove(targetDir); err != nil {
						fmt.Println(aurora.Red("UNEXPECTED: Error removing linked folder: " + targetDir))
						os.Exit(1)
					}
					lines = append(lines, aurora.Yellow("Replaced linked folder with a real folder: "+targetDir).String())
				}
			}
		}

		for _, target := range config.LinkTargets {
			targetPath := helpers.ResolvePath(target)
			status := helpers.LinkStatus(sourcePath, targetPath)
			if helpers.GenerateSymlink(sourcePath, targetPath, config.InheritPerm) == nil {
				newlyCreatedFiles = append(newlyCreatedFiles, targetPath)
				if status != "unchanged" {
					lines = append(lines, changeLine(status, "\uf0c1", target))
				}
			} else {
				allUpToDate = false
			}
		}

		for _, target := range config.CopyTargets {
			targetPath := helpers.ResolvePath(target)
			status := helpers.CopyStatus(sourcePath, targetPath)
			if helpers.CopyFile(sourcePath, targetPath, config.InheritPerm) == nil {
				newlyCreatedFiles = append(newlyCreatedFiles, targetPath)
				if status != "unchanged" {
					lines = append(lines, changeLine(status, "\uf0c5", targetPath))
				}
			} else {
				allUpToDate = false
			}
		}

		if len(lines) > 0 {
			allUpToDate = false
			fmt.Println(aurora.Blue(config.Source))
			fmt.Println(strings.Join(lines, "\n"))
			fmt.Println()
		}
	}

	if !helpers.IsWSL() {
		lockFile, _ := os.ReadFile(helpers.ResolvePath("@/.local/symlink.lock"))
		for _, file := range strings.Split(string(lockFile), "\n") {
			if file == "" || slices.Contains(newlyCreatedFiles, file) {
				continue
			}
			if slices.ContainsFunc(newlyCreatedFiles, func(created string) bool {
				return strings.HasPrefix(created, file+string(filepath.Separator))
			}) {
				continue
			}
			allUpToDate = false
			fmt.Println(aurora.Red("-"), aurora.Faint(file))
			os.RemoveAll(file)
		}

		lockPath := helpers.ResolvePath("@/.local/symlink.lock")
		os.WriteFile(lockPath, []byte(strings.Join(newlyCreatedFiles, "\n")), 0o644)
		helpers.ApplyUserOwnership(lockPath)
	}

	if allUpToDate {
		fmt.Println(aurora.Green(fmt.Sprintf("\uf00c All %d links and copies are up to date", len(newlyCreatedFiles))))
	}

	fmt.Println()
	opencode.Configure()
	configureWSL()
}

func changeLine(status string, icon string, target string) string {
	switch status {
	case "added":
		return fmt.Sprint(aurora.Green("+"), " ", aurora.Green(icon), " ", target)
	case "updated":
		return fmt.Sprint(aurora.Yellow("~"), " ", aurora.Yellow(icon), " ", target)
	default:
		panic("unknown change status: " + status)
	}
}

func configureWSL() {
	if runtime.GOOS != "windows" {
		return
	}

	fmt.Println()
	fmt.Println(aurora.Blue("Updating WSL configuration"))
	cmd := exec.Command(
		"wsl.exe",
		"--distribution", "Ubuntu-26.04",
		"--user", "sayad",
		"--cd", "~",
		"--exec", "/bin/bash", "-lc",
		`cd "$HOME/.dotfiles" && "$HOME/.local/bin/mise" exec -- ./.local/bin.linux/config-init`,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Println(aurora.Red("Failed to update WSL configuration: " + err.Error()))
	}
}
