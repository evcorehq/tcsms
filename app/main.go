package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/tfkhdyt/forum-api-go/app/websocket" // Import the new websocket package
	"strings" // Import strings for joining client IDs
)

// clientUpdateMsg is a message type for receiving updates about connected clients.
type clientUpdateMsg []string

type model struct {
	width            int
	height           int
	connectedClients []string // Stores the IDs of connected WebSocket clients
	clientUpdateChan chan []string // Channel to receive client updates
}

// waitForClientUpdates listens for client updates on the channel and sends them as messages.
func waitForClientUpdates(ch chan []string) tea.Cmd {
	return func() tea.Msg {
		return clientUpdateMsg(<-ch)
	}
}

func (m model) Init() tea.Cmd {
	// Start listening for client updates
	return waitForClientUpdates(m.clientUpdateChan)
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
	case clientUpdateMsg:
		m.connectedClients = msg
		return m, waitForClientUpdates(m.clientUpdateChan) // Continue listening for next update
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

	clientListStyle := lipgloss.NewStyle().
		Align(lipgloss.Center).
		Width(m.width).
		MarginTop(1)

	// Calculate vertical centering for the main text
	// Adjusting to make space for the client list
	mainTextHeight := 2 // "the csms" + "an evcore project"
	clientTextHeight := 0
	if len(m.connectedClients) > 0 {
		clientTextHeight = len(m.connectedClients) + 1 // +1 for "Connected Clients:"
	} else {
		clientTextHeight = 1 // for "Connected Clients: None"
	}
	
	totalContentHeight := mainTextHeight + clientTextHeight
	verticalPadding := (m.height - totalContentHeight) / 2
	if verticalPadding < 0 {
		verticalPadding = 0
	}

	content := ""
	for i := 0; i < verticalPadding; i++ {
		content += "\n"
	}

	// Render the main text
	content += mainStyle.Render("the csms") + "\n"
	content += subStyle.Render("an evcore project")

	// Render connected clients
	var clientListString string
	if len(m.connectedClients) == 0 {
		clientListString = "Connected Clients: None"
	} else {
		clientListString = "Connected Clients (" + fmt.Sprintf("%d", len(m.connectedClients)) + "):\n"
		clientListString += strings.Join(m.connectedClients, "\n")
	}
	content += "\n" + clientListStyle.Render(clientListString)

	return content
}

func main() {
	clientUpdateChan := make(chan []string)

	// Start the WebSocket server and pass the channel
	websocket.Start(8080, clientUpdateChan)

	initialModel := model{
		clientUpdateChan: clientUpdateChan,
	}

	p := tea.NewProgram(
		initialModel,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
	}
}
