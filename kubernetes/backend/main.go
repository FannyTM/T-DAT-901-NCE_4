package main

import (
    "log"
    "github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
    "github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
    "github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/websocket"
	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/controllers"
)

func main() {
	// Initialize database connection
	db := database.GetDatabase()
	if db == nil {
		log.Fatal("Failed to connect to the database")
	}
	log.Println("Connected to ClickHouse database")

	// Create WebSocket manager
	manager := websocket.NewManager(db)
	// Start the manager
	go manager.Start()
	// Broadcast data to WebSocket clients
	go manager.BroadcastData()

	// Setup router
	r := gin.Default()

	// Configure CORS
	r.Use(cors.New(cors.Config{
	    AllowAllOrigins: true, // Allows all origins, disable in production for security
	    AllowMethods:    []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}, // Ensure OPTIONS for preflight requests
	    AllowHeaders:    []string{"Origin", "Content-Type", "Accept", "Authorization"}, // Include 'Authorization' if needed
	    ExposeHeaders:   []string{"Content-Length"}, // Allow client to access specified headers
	    AllowCredentials: true, // Set to true if cookies or Authorization headers are used
	}))


	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		websocket.HandleWebSocket(c, manager)
	})

	// Historical data endpoint
	r.GET("/historical", func(c *gin.Context) {
		controllers.GetCryptoDataHistory(c, db)
	})

	// Start the server
	r.Run(":8000")
}
