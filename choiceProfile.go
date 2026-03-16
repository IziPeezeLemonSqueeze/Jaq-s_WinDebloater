package main

import (
	"fmt"
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	choices       []string         // items on the to-do list
	cursor        int              // which to-do list item our cursor is pointing at
	selected      map[int]struct{} // which to-do items are selected
	selectedMenu  []int
	idxSubMenu    int
	done          bool
	idxMenu       int
	isConfirmMenu bool
}

type SaveSelectedData struct {
	UWP      []string
	SERVICES []string
	REGISTRY []string
	TASK     []string
}

var SaveData SaveSelectedData

func (m *model) selectedChoiceValues() []string {
	if len(m.selected) == 0 {
		return nil
	}

	keys := slices.Collect(maps.Keys(m.selected))
	slices.Sort(keys)

	values := make([]string, 0, len(keys))
	for _, idx := range keys {
		if idx >= 0 && idx < len(m.choices) {
			values = append(values, m.choices[idx])
		}
	}

	return values
}

func (m *model) clearSelected() {
	for k := range m.selected {
		delete(m.selected, k)
	}
	m.cursor = 0
	m.choices = []string{}
}

func (m *model) setChoiceUWP(choice Profile) {
	m.clearSelected()
	for _, uwp := range choice.UWP {
		m.choices = append(m.choices, (uwp.Name))
	}
}

func (m *model) setChoiceRegistry(choice Profile) {
	m.clearSelected()
	for _, reg := range choice.Registry {
		m.choices = append(m.choices, (reg.Value))
	}
}

func (m *model) setChoiceServices(choice Profile) {
	m.clearSelected()
	for _, serv := range choice.Services {
		m.choices = append(m.choices, (serv.Name))
	}
}

func (m *model) setChoiceTask(choice Profile) {
	m.clearSelected()
	for _, task := range choice.Tasks {
		m.choices = append(m.choices, (task.Name))
	}
}

func (m *model) setChoiceComplete() {
	m.clearSelected()
	m.choices = []string{"Si", "No"}
}

var profilesRetrieved *Profile

func InitialModel(prof *Profile) model {

	profilesRetrieved = prof
	var choices []string

	choices = []string{"UWP", "SERVICES", "REGISTRY", "TASKS"}

	return model{
		// Our to-do list is a grocery list
		choices:    choices,
		idxMenu:    0,
		idxSubMenu: 0,
		// A map which indicates which choices are selected. We're using
		// the map like a mathematical set. The keys refer to the indexes
		// of the `choices` slice, above.
		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		case "a":
			if m.idxMenu != 2 {
				for i := range m.choices {
					m.selected[i] = struct{}{}
				}
			}

		// These keys should exit the program.
		case "ctrl+c", "q":
			if m.idxMenu != 3 {
				return m, tea.Quit
			}

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		// The enter key and the space bar toggle the selected state for the
		// item that the cursor is pointing at.
		case "space":

			if m.idxMenu == 2 {
				if _, ok := m.selected[m.cursor]; !ok {
					m.selected = map[int]struct{}{m.cursor: {}}
				}
			} else {
				_, ok := m.selected[m.cursor]
				if ok {
					delete(m.selected, m.cursor)
				} else {
					m.selected[m.cursor] = struct{}{}
				}
			}

		case "enter":
			if m.idxMenu != 2 {
				m.saveState()
				m.handlerMenu()
			} else {
				if _, ok := m.selected[0]; ok {
					m.idxMenu = 3
					return m, runDebloatCmd()
				} else {
					fmt.Println("\nAddio...")
					return m, tea.Quit
				}
			}
		}

	case DebloatMessage:
		if msg.Err != nil {
			fmt.Println("Errore SaveProfileEdited : ", msg.Err)
		}
		return m, tea.Quit
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func runDebloatCmd() tea.Cmd {

	return func() tea.Msg {
		return RunDebloat()
	}
}

func (m *model) saveState() {
	switch m.idxMenu {
	case 0:
		if len(m.selected) == 0 {
			return
		} else {
			m.selectedMenu = slices.Collect(maps.Keys(m.selected))
			slices.Sort(m.selectedMenu)
			m.clearSelected()
			m.idxMenu++
		}
	case 1:
		if m.idxSubMenu >= len(m.selectedMenu) {
			return
		}

		selectedValues := m.selectedChoiceValues()
		switch m.selectedMenu[m.idxSubMenu] {
		case 0:
			SaveData.UWP = selectedValues
		case 1:
			SaveData.SERVICES = selectedValues
		case 2:
			SaveData.REGISTRY = selectedValues
		case 3:
			SaveData.TASK = selectedValues
		}
		m.idxSubMenu++
	}
}

func (m *model) handlerMenu() {

	if len(m.selectedMenu) <= 0 {
		return
	}

	if m.idxSubMenu >= len(m.selectedMenu) {
		m.isConfirmMenu = true
		m.idxMenu = 2
		m.setChoiceComplete()
		return
	}
	if m.idxMenu > 2 {
		m.isConfirmMenu = true
		m.idxMenu = 2
	}

	switch m.idxMenu {
	case 1:

		switch m.selectedMenu[m.idxSubMenu] {
		case 0:
			m.setChoiceUWP(*profilesRetrieved)

		case 1:
			m.setChoiceServices(*profilesRetrieved)

		case 2:
			m.setChoiceRegistry(*profilesRetrieved)

		case 3:
			m.setChoiceTask(*profilesRetrieved)

		}

	}
}

func (m model) View() tea.View {
	var s string

	s = "Jaq's Win Debloater\n\n"

	switch m.idxMenu {
	case 0:
		s += "Scegli cosa debloatare\n\n"

	case 2:
		s += "Avvio ?\n\n"

	case 3:
		s += "\n === DEBLOATING NON CHIUDERE QUESTA FINESTRA === "
		s += "\nDebloating Eseguito con successo..."

	default:
		switch m.selectedMenu[m.idxSubMenu] {
		case 0:
			s += "Scegli in UWP:\n\n"
		case 1:
			s += "Scegli in Services:\n\n"

		case 2:
			s += "Scegli in Registry:\n\n"

		case 3:
			s += "Scegli in Task:\n\n"
		}

	}

	// Iterate over our choices
	for i, choice := range m.choices {

		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}

		// Is this choice selected?
		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x" // selected!
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	if m.idxMenu != 3 {
		s += "\nPress q to quit. | a to select all\n"
	}

	return tea.NewView(s)
}
