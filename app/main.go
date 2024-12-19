package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	width  int
	height int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	mainStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("6")). // Teal color
		Align(lipgloss.Center).
		Width(m.width)

	subStyle := lipgloss.NewStyle().
		Align(lipgloss.Center).
		Width(m.width)

	// Calculate vertical centering
	verticalPadding := m.height/2 - 1
	content := ""
	for i := 0; i < verticalPadding; i++ {
		content += "\n"
	}

	// Render the text
	content += mainStyle.Render("the csms") + "\n"
	content += subStyle.Render("an evcore project")

	return content
}

func main() {
	p := tea.NewProgram(
		model{},
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
	}
}
