package main

type Profile struct {
	UWP      []UWPEntry      `json:"uwp"`
	Services []ServiceEntry  `json:"services"`
	Tasks    []TaskEntry     `json:"tasks"`
	Registry []RegistryEntry `json:"registry"`
	Tweaks   []TweakEntry    `json:"tweaks"`
}

type UWPEntry struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Command        []string `json:"command"`
	RestoreCommand []string `json:"restore_command"`
	Risk           string   `json:"risk"`
	RebootRequired bool     `json:"reboot_required"`
	Restorable     bool     `json:"restorable"`
	Exec           bool     `json:"exec"`
}

type ServiceEntry struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Command        []string `json:"command"`
	RestoreCommand []string `json:"restore_command"`
	Risk           string   `json:"risk"`
	RebootRequired bool     `json:"reboot_required"`
	Restorable     bool     `json:"restorable"`
	Exec           bool     `json:"exec"`
}

type TaskEntry struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Command        []string `json:"command"`
	RestoreCommand []string `json:"restore_command"`
	Risk           string   `json:"risk"`
	RebootRequired bool     `json:"reboot_required"`
	Restorable     bool     `json:"restorable"`
	Exec           bool     `json:"exec"`
}

type RegistryEntry struct {
	Key            string   `json:"key"`
	Value          string   `json:"value"`
	Data           int      `json:"data"`
	Type           string   `json:"type"`
	Description    string   `json:"description"`
	Command        []string `json:"command"`
	RestoreCommand []string `json:"restore_command"`
	Risk           string   `json:"risk"`
	RebootRequired bool     `json:"reboot_required"`
	Restorable     bool     `json:"restorable"`
	Exec           bool     `json:"exec"`
}

type TweakEntry struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Requires       string   `json:"requires"`
	Command        []string `json:"command"`
	RestoreCommand []string `json:"restore_command"`
	Risk           string   `json:"risk"`
	RebootRequired bool     `json:"reboot_required"`
	Restorable     bool     `json:"restorable"`
	Exec           bool     `json:"exec"`
}
