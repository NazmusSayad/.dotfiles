//go:build !windows

package helpers

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"dotfiles/src/utils"

	"github.com/logrusorgru/aurora/v4"
)

func isRunningAsAdmin() bool {
	return os.Geteuid() == 0
}

func EnsureAdminExecution() {
	if isRunningAsAdmin() {
		return
	}

	exe, exeErr := os.Executable()
	if exeErr != nil {
		fmt.Println("Failed to get executable path.")
		os.Exit(1)
	}

	if utils.IsCommandInPath("sudo") {
		cmd := exec.Command("sudo", append([]string{exe}, os.Args[1:]...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			fmt.Println("Failed to run sudo as admin.")
			os.Exit(1)
		}

		os.Exit(0)
	}

	fmt.Println("sudo not found in PATH")
	os.Exit(1)
}

func AuthenticateSudo() {
	if isRunningAsAdmin() {
		return
	}

	fmt.Println("◯", aurora.Faint("Asking for admin access..."))
	if err := ExecNativeCommand([]string{"sudo", "--validate"}); err != nil {
		fmt.Println(aurora.Red("Failed to get admin access: " + err.Error()))
		os.Exit(1)
	}
	fmt.Println()

	os.Setenv("HOMEBREW_SUDO_CHECKED", "1")

	go func() {
		for range time.Tick(time.Minute) {
			exec.Command("sudo", "--non-interactive", "--validate").Run()
		}
	}()
}
