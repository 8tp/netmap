package app

import "github.com/charmbracelet/bubbletea"

type keyMap struct {
	Up      tea.Key
	Down    tea.Key
	Quit    tea.Key
	Tab     tea.Key
	Enter   tea.Key
	Rescan  tea.Key
	Sort    tea.Key
	Export  tea.Key
	Topo    tea.Key
	Help    tea.Key
	Pause   tea.Key
}
