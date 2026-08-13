package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
)

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// origin := r.Header.Get("Origin")
		// if origin == "http://front.default.svc.cluster.local:5173" {
			// return true
		// }
		// return false
		return true
	},
}

// Client represents a WebSocket client
type Client struct {
	Conn *websocket.Conn
}

// Manager handles WebSocket clients and broadcasting
type Manager struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	DB         *gorm.DB
	Mutex      sync.Mutex
}

// NewManager initializes and returns a new WebSocket manager
func NewManager(db *gorm.DB) *Manager {
	return &Manager{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		DB:         db,
	}
}

// Start runs the manager to handle client registration, unregistration, and broadcasting
func (m *Manager) Start() {
    for {
        select {
        case client := <-m.Register:
            m.AddClient(client)
        case client := <-m.Unregister:
            m.RemoveClient(client)
        case message := <-m.Broadcast:
            m.Mutex.Lock()
            for client := range m.Clients {
                if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
                    log.Println("Error sending data to WebSocket client:", err)
                    client.Conn.Close()
                    delete(m.Clients, client)
                }
            }
            m.Mutex.Unlock()
        }
    }
}

// Register a new WebSocket client
func (m *Manager) AddClient(client *Client) {
	m.Mutex.Lock()
	defer m.Mutex.Unlock()
	m.Clients[client] = true
	log.Println("Client connected:", client.Conn.RemoteAddr())
}

// Unregister a WebSocket client
func (m *Manager) RemoveClient(client *Client) {
	m.Mutex.Lock()
	defer m.Mutex.Unlock()
	delete(m.Clients, client)
	client.Conn.Close()
	log.Println("Client disconnected:", client.Conn.RemoteAddr())
}

// Broadcast fetches the latest data, organizes it into the new format, and sends it to all clients
func (m *Manager) BroadcastData() {
	var lastBinanceTimestamp, lastCoinGeckoTimestamp, lastTrustScoreTimestamp time.Time

	for {
		var binanceData, coingeckoData []database.Crypto
		var trustScores []database.Trust_score

		// Fetch latest data for Binance and CoinGecko
		if err := m.DB.Where("symbol IN ?", []string{"BTC", "ETH"}).
			Where("source = ?", "binance").
			Order("timestamp desc").
			Find(&binanceData).Error; err != nil {
			log.Println("Error fetching data from Binance:", err)
			time.Sleep(10 * time.Second)
			continue
		}

		if err := m.DB.Where("symbol IN ?", []string{"BTC", "ETH"}).
			Where("source = ?", "coingecko").
			Order("timestamp desc").
			Find(&coingeckoData).Error; err != nil {
			log.Println("Error fetching data from CoinGecko:", err)
			time.Sleep(10 * time.Second)
			continue
		}

		// Fetch latest trust scores
		if err := m.DB.Unscoped().
			Where("symbol IN ?", []string{"BTC", "ETH"}).
			Order("created_at desc").
			Find(&trustScores).Error; err != nil {
			log.Println("Error fetching trust scores:", err)
			time.Sleep(10 * time.Second)
			continue
		}

		// Check if there are new entries in the database
		if len(binanceData) > 0 && binanceData[0].Timestamp.After(lastBinanceTimestamp) {
			lastBinanceTimestamp = binanceData[0].Timestamp
		} else if len(coingeckoData) > 0 && coingeckoData[0].Timestamp.After(lastCoinGeckoTimestamp) {
			lastCoinGeckoTimestamp = coingeckoData[0].Timestamp
		} else if len(trustScores) > 0 && trustScores[0].CreatedAt.After(lastTrustScoreTimestamp) {
			lastTrustScoreTimestamp = trustScores[0].CreatedAt
		} else {
			// No new data
			log.Println("No new data available")
			time.Sleep(10 * time.Second)
			continue
		}

		// Collect trust scores
		trustScoreData := make(map[string]float64)
		for _, score := range trustScores {
			trustScoreData[score.Symbol] = score.Rate
		}

		// Build the final data structure
		response := []map[string]interface{}{
			{
				"symbol": "BTC",
				"name":   "Bitcoin",
				"values": []map[string]interface{}{
					{"source": "coingecko", "value": findPrice("BTC", coingeckoData)},
					{"source": "binance", "value": findPrice("BTC", binanceData)},
				},
				"feeling": trustScoreData["BTC"],
			},
			{
				"symbol": "ETH",
				"name":   "Ethereum",
				"values": []map[string]interface{}{
					{"source": "coingecko", "value": findPrice("ETH", coingeckoData)},
					{"source": "binance", "value": findPrice("ETH", binanceData)},
				},
				"feeling": trustScoreData["ETH"],
			},
		}

		// Log the response
		log.Printf("Data to be sent to clients: %+v", response)

		// Serialize to JSON
		data, err := json.Marshal(response)
		if err != nil {
			log.Println("Error marshalling data:", err)
			time.Sleep(10 * time.Second)
			continue
		}

		// Broadcast to WebSocket clients
		log.Println("Broadcasting data to clients")
		m.Broadcast <- data

		// Wait before the next update
		time.Sleep(10 * time.Second)
	}
}

// findPrice fetches the latest price for a given symbol from a slice of Crypto data
func findPrice(symbol string, data []database.Crypto) float64 {
	for _, record := range data {
		if record.Symbol == symbol {
			return record.Price
		}
	}
	return 0
}

// HandleWebSocket upgrades the HTTP connection to a WebSocket and adds the client to the manager
func HandleWebSocket(c *gin.Context, manager *Manager) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to upgrade to WebSocket:", err)
		return
	}
	client := &Client{Conn: conn}
	manager.AddClient(client)
	defer manager.RemoveClient(client)

	// Keep the connection open
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			log.Println("Client disconnected:", err)
			break
		}
	}
}