package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	width  int
	height int
}

// Init is called when the program starts.
func (m model) Init() tea.Cmd {
	return nil
}

// Update is called when messages are received.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update the model with the terminal size
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

// View is called to draw the UI.
func (m model) View() string {
	// The text to display
	text := "the csms"

	// Calculate the position to center the text
	row := m.height / 2
	col := (m.width - len(text)) / 2

	// Create a buffer for the full screen with centered text
	screen := make([]string, m.height)
	for i := range screen {
		if i == row {
			screen[i] = fmt.Sprintf("%*s%s", col, "", text)
		} else {
			screen[i] = ""
		}
	}

	return fmt.Sprintf("\n%s\n", fmt.Sprint(screen))
}

func main() {
	// Initialize the Bubble Tea program
	p := tea.NewProgram(model{})

	// Run the program
	if err := p.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting app: %v\n", err)
		os.Exit(1)
	}
}
