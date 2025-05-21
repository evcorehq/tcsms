package websocket

import (
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Client represents a connected WebSocket client.
type Client struct {
	ID   string
	Conn *websocket.Conn
}

// ConnectionManager manages active WebSocket connections.
type ConnectionManager struct {
	clients         map[string]*Client
	mu              sync.Mutex
	clientUpdateChan chan []string // Channel to send client ID updates
}

// NewConnectionManager creates a new ConnectionManager.
func NewConnectionManager(clientUpdateChan chan []string) *ConnectionManager {
	return &ConnectionManager{
		clients:         make(map[string]*Client),
		clientUpdateChan: clientUpdateChan,
	}
}

// GetClientIDs returns a slice of current client IDs.
func (cm *ConnectionManager) GetClientIDs() []string {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	ids := make([]string, 0, len(cm.clients))
	for id := range cm.clients {
		ids = append(ids, id)
	}
	return ids
}

// AddClient adds a client to the manager and sends an update.
func (cm *ConnectionManager) AddClient(client *Client) {
	cm.mu.Lock()
	cm.clients[client.ID] = client
	cm.mu.Unlock() // Unlock before sending to channel to avoid potential deadlock if receiver is slow
	log.Printf("Client %s connected from %s", client.ID, client.Conn.RemoteAddr())
	cm.clientUpdateChan <- cm.GetClientIDs()
}

// RemoveClient removes a client from the manager and sends an update.
func (cm *ConnectionManager) RemoveClient(clientID string) {
	cm.mu.Lock()
	client, ok := cm.clients[clientID]
	if ok {
		delete(cm.clients, clientID)
		// It's important to unlock before closing the connection and sending on the channel
		// to prevent potential deadlocks.
		cm.mu.Unlock()
		client.Conn.Close()
		log.Printf("Client %s disconnected", clientID)
		cm.clientUpdateChan <- cm.GetClientIDs()
	} else {
		cm.mu.Unlock()
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all connections
	},
}

// manager is now initialized in Start()
var manager *ConnectionManager

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Error upgrading to WebSocket:", err)
		return
	}

	client := &Client{
		ID:   uuid.New().String(),
		Conn: conn,
	}
	manager.AddClient(client)

	go readMessages(client)
}

func readMessages(client *Client) {
	defer manager.RemoveClient(client.ID)

	for {
		_, p, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Error reading message from client %s: %v", client.ID, err)
			}
			break // Exit loop on error (client disconnected)
		}
		log.Printf("Received message from client %s: %s", client.ID, p)
		// For now, we just log the message. In the future, we might process it or broadcast it.
	}
}

// Start starts the WebSocket server on the given port.
// It runs the server in a new goroutine to avoid blocking.
// It now takes a clientUpdateChan to send client list updates to the UI.
func Start(port int, clientUpdateChan chan []string) {
	manager = NewConnectionManager(clientUpdateChan) // Initialize the global manager
	go func() {
		http.HandleFunc("/ws", handleWebSocket)
		addr := ":" + strconv.Itoa(port)
		log.Printf("WebSocket server starting on port %d", port)
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("Failed to start WebSocket server: %v", err)
		}
	}()
}
