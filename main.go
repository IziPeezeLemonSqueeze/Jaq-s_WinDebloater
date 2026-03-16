package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/sys/windows"
)

type RunResult struct {
	Name    string
	Success bool
	Error   string
}

var lastExecutionDuration time.Duration

func main() {

	if !isAdmin() {
		fmt.Println("Administration right permission required")
		//os.Exit(0)
	}

	dryrun := false
	args := os.Args[1:]
	var configFile string

	if len(args) == 0 {
		fmt.Println("COMANDI")
		os.Exit(1)
	}

	for i := range args {
		switch args[i] {
		case "--config":
			if len(args[i+1]) > 0 {
				configFile = args[i+1]
			}
		case "--restore":

		case "--dry-run":
			dryrun = true

		}
	}

	if configFile != "" {
		profilesExtracted, err := LoadConfig(configFile)
		if err != nil {
			fmt.Println("ERROR CONFIG FILE ", err)

		}
		SetProfileRetrievedInUse(profilesExtracted, GetConfigFilePath(configFile))
		renderConsole(profilesExtracted)
	}
	if lastExecutionDuration > 0 {
		fmt.Printf("Tempo esecuzione: %s\n", lastExecutionDuration)
	}

	fmt.Println("Is DRY_RUN ", dryrun)
	fmt.Println("ARGS ", args)
	fmt.Println("CONFIG PATH ", GetConfigFilePath(configFile))
}

func renderConsole(functions *Profile) {

	p := tea.NewProgram(InitialModel(functions), tea.WithWindowSize(500, 500))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func isAdmin() bool {
	token := windows.Token(0)
	elevated := token.IsElevated()
	return elevated
}

func runCommand(command string) error {
	var cmd *exec.Cmd

	if strings.HasPrefix(command, "reg ") {
		// esegui reg.exe direttamente
		parts := strings.Fields(command)
		cmd = exec.Command(parts[0], parts[1:]...)
	} else {
		// tutto il resto via PowerShell
		cmd = exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", command)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("comando fallito [%s]: %w", command, err)
	}
	return nil
}

func LaunchCommands() error {

	if profile == nil {
		return fmt.Errorf("profilo non caricato")
	}

	allCommands := make(map[string][]string)
	for i := range profile.UWP {
		data := profile.UWP[i]
		if data.Exec {
			allCommands["uwp"] = append(allCommands["uwp"], data.Command...)
		}
	}
	for i := range profile.Services {
		data := profile.Services[i]
		if data.Exec {
			allCommands["services"] = append(allCommands["services"], data.Command...)
		}
	}
	for i := range profile.Registry {
		data := profile.Registry[i]
		if data.Exec {
			allCommands["registry"] = append(allCommands["registry"], data.Command...)
		}
	}
	for i := range profile.Tasks {
		data := profile.Tasks[i]
		if data.Exec {
			allCommands["task"] = append(allCommands["task"], data.Command...)
		}
	}

	start := time.Now()
	var failed int
	var firstErr error
	groupOrder := []string{"uwp", "services", "registry", "task"}
	for _, groupCmd := range groupOrder {
		cmds := allCommands[groupCmd]
		for _, cmd := range cmds {
			if err := runCommand(cmd); err != nil {
				fmt.Println(err)
				failed++
				if firstErr == nil {
					firstErr = fmt.Errorf("[%s] %w", groupCmd, err)
				}
			}
		}
	}

	lastExecutionDuration = time.Since(start)
	fmt.Printf("Tempo esecuzione: %s\n", lastExecutionDuration)
	if firstErr != nil {
		return fmt.Errorf("%d comandi falliti, primo errore: %w", failed, firstErr)
	}
	return nil
}
