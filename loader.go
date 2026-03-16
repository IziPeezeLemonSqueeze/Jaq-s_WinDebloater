package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func GetConfigFilePath(path string) string {

	if path != "" && len(path) > 0 {
		return path
	}

	exePath, err := os.Executable()
	var configPath string
	if err == nil {
		configPath = filepath.Join(filepath.Dir(exePath), "profile.json")
	}
	fmt.Println("Config file found ", configPath)
	return configPath

}

func LoadConfig(path string) (*Profile, error) {
	data, err := os.ReadFile(GetConfigFilePath(path))

	if err != nil {
		return nil, fmt.Errorf("Impossibile leggere il file:  %w", err)
	}

	var profile Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		return nil, fmt.Errorf("Errore nel parsing  del config: %w", err)
	}

	return &profile, nil
}

var profile *Profile
var pathProfile string

func SetProfileRetrievedInUse(prof *Profile, path string) {
	profile = prof
	pathProfile = path
}

func SaveProfileEdited() error {
	if profile == nil {
		return fmt.Errorf("Profilo non trovato")
	}

	selectedUWP := make(map[string]struct{}, len(SaveData.UWP))
	for _, name := range SaveData.UWP {
		selectedUWP[name] = struct{}{}
	}
	selectedServices := make(map[string]struct{}, len(SaveData.SERVICES))
	for _, name := range SaveData.SERVICES {
		selectedServices[name] = struct{}{}
	}
	selectedRegistry := make(map[string]struct{}, len(SaveData.REGISTRY))
	for _, value := range SaveData.REGISTRY {
		selectedRegistry[value] = struct{}{}
	}
	selectedTasks := make(map[string]struct{}, len(SaveData.TASK))
	for _, name := range SaveData.TASK {
		selectedTasks[name] = struct{}{}
	}

	for i := range profile.UWP {
		_, ok := selectedUWP[profile.UWP[i].Name]
		profile.UWP[i].Exec = ok
	}
	for i := range profile.Services {
		_, ok := selectedServices[profile.Services[i].Name]
		profile.Services[i].Exec = ok
	}
	for i := range profile.Registry {
		_, ok := selectedRegistry[profile.Registry[i].Value]
		profile.Registry[i].Exec = ok
	}
	for i := range profile.Tasks {
		_, ok := selectedTasks[profile.Tasks[i].Name]
		profile.Tasks[i].Exec = ok
	}

	data, err := json.MarshalIndent(profile, "", "	")
	if err != nil {
		return fmt.Errorf("errore nel marshal del profilo: %w", err)
	}
	data = append(data, '\n')

	targetPath := filepath.Clean(pathProfile)
	if targetPath == "" || targetPath == "." {
		targetPath = GetConfigFilePath("")
	}

	if err := os.WriteFile(targetPath, data, 0644); err != nil {
		return fmt.Errorf("errore scrittura file %s: %w", targetPath, err)
	}

	return nil
}
