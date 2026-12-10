package helpers

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/term"
	"github.com/logrusorgru/aurora/v4"
)

const machineFile = "@/.local/machine"

type Machine struct {
	ID          string   `yaml:"-"`
	OS          string   `yaml:"OS"`
	WSL         bool     `yaml:"WSL"`
	Name        string   `yaml:"Name"`
	Description string   `yaml:"Description"`
	Notes       []string `yaml:"Notes"`
	Workstation bool     `yaml:"Workstation"`
	SSH         []string `yaml:"SSH"`
	PasswordEnv string   `yaml:"PasswordEnv"`
}

func ReadMachines() []Machine {
	var machines []Machine
	for id, machine := range ReadConfig[map[string]Machine]("#/machines.yml") {
		machine.ID = id
		machines = append(machines, machine)
	}
	slices.SortFunc(machines, func(a, b Machine) int {
		return strings.Compare(a.ID, b.ID)
	})
	return machines
}

func (machine Machine) SSHHost() string {
	for _, address := range machine.SSH {
		host, _, _ := strings.Cut(address, ":")
		if net.ParseIP(host) == nil {
			return address
		}
	}
	exitWithError(machine.ID + " has no SSH hostname in machines.yml")
	return ""
}

func CurrentMachinePassword() string {
	return os.Getenv(CurrentMachine(ReadMachines()).PasswordEnv)
}

func CurrentMachine(machines []Machine) Machine {
	path := ResolvePath(machineFile)
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		exitWithError("failed to read " + path + ": " + err.Error())
	}
	byID := map[string]Machine{}
	for _, machine := range machines {
		byID[machine.ID] = machine
	}
	saved := strings.TrimSpace(string(data))
	if machine, found := byID[saved]; found {
		return machine
	}

	if saved != "" {
		fmt.Println(aurora.Yellow(path + " says " + saved + ", which is not a machine in machines.yml"))
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		exitWithError("no machine picked in " + path + ". Run any dotfiles script in a terminal on this machine to pick it")
	}

	ids := slices.Sorted(maps.Keys(byID))
	width := 0
	for _, id := range ids {
		width = max(width, len(id))
	}
	var options []huh.Option[string]
	for _, id := range ids {
		options = append(options, huh.NewOption(fmt.Sprintf("%-*s  %s", width, id, aurora.Faint(byID[id].Name)), id))
	}
	var picked string
	err = huh.NewSelect[string]().
		Title(aurora.Blue("Which machine is this?").String()).
		Options(options...).
		Value(&picked).
		WithTheme(HuhTheme()).
		Run()
	if errors.Is(err, huh.ErrUserAborted) {
		exitWithError("no machine picked")
	}
	if err != nil {
		exitWithError("failed to pick a machine: " + err.Error())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		exitWithError("failed to create " + filepath.Dir(path) + ": " + err.Error())
	}
	if err := os.WriteFile(path, []byte(picked+"\n"), 0o644); err != nil {
		exitWithError("failed to save " + path + ": " + err.Error())
	}
	fmt.Println(aurora.Faint("Saved " + picked + " to " + path))
	return byID[picked]
}

func WorkstationMachine(machines []Machine) Machine {
	return onlyMachine(machines, "Workstation", func(machine Machine) bool {
		return machine.Workstation
	})
}

func onlyMachine(machines []Machine, description string, match func(Machine) bool) Machine {
	var found []Machine
	for _, machine := range machines {
		if match(machine) {
			found = append(found, machine)
		}
	}
	if len(found) != 1 {
		exitWithError(fmt.Sprintf("machines.yml has %d machines for %s, expected 1", len(found), description))
	}
	return found[0]
}

func exitWithError(message string) {
	fmt.Println(aurora.Red("Error: " + message))
	os.Exit(1)
}
