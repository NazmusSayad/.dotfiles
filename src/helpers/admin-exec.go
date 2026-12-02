//go:build windows

package helpers

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"dotfiles/src/utils"
)

func isRunningAsAdmin() bool {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive",
		"(New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)")

	var out bytes.Buffer
	cmd.Stdout = &out

	err := cmd.Run()
	if err != nil {
		fmt.Println("Failed to check if running as admin.")
		os.Exit(1)
	}

	return strings.TrimSpace(out.String()) == "True"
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

	if utils.IsCommandInPath("gsudo") {
		cmd := exec.Command("gsudo", append([]string{exe}, os.Args[1:]...)...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			fmt.Println("Failed to run gsudo as admin.")
			os.Exit(1)
		}

		os.Exit(0)
	}

	fmt.Println("Relaunching with elevated privileges...")

	startProcess := "Start-Process -FilePath " + powershellQuote(exe) + " -Verb RunAs"
	if len(os.Args) > 1 {
		quotedArgs := []string{}
		for _, arg := range os.Args[1:] {
			quotedArgs = append(quotedArgs, powershellQuote(arg))
		}
		startProcess += " -ArgumentList " + strings.Join(quotedArgs, ",")
	}
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", startProcess)
	err := cmd.Run()
	if err != nil {
		fmt.Println("Failed to relaunch with elevated privileges.")
		os.Exit(1)
	}

	os.Exit(0)
}

func powershellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func AuthenticateSudo() {
	panic("AuthenticateSudo is not supported on Windows, use EnsureAdminExecution")
}
