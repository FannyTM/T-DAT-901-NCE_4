package controllers

import (
	"net/http"
	"log"

	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/backend/repositories"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetCryptoDataHistory returns the historical data for cryptos
func GetCryptoDataHistory(c *gin.Context, db *gorm.DB) {
	// Define symbols and sources
	cryptos := []struct {
		Symbol string
		Name   string
	}{
		{"BTC", "Bitcoin"},
		{"ETH", "Ethereum"},
	}
	sources := []string{"coingecko", "binance"}

	// Limit for historical data
	limit := 100

	var response []map[string]interface{}

	// Fetch trust score for each crypto
	symbols := []string{"BTC", "ETH"}
	trustScores, err := repositories.FetchTrustScores(db, symbols)
	log.Printf("Fetched trust scores: %+v\n", trustScores)

	if err != nil {
		log.Printf("Failed to fetch trust score: %v\n", err)
		trustScores = map[string]float64{"BTC": 1, "ETH": 1}
	}

	// Fetch data for each crypto and source
	for _, crypto := range cryptos {
		values := []map[string]interface{}{}
		for _, source := range sources {
			prices, err := repositories.FetchCryptoDataHistoryBySource(db, crypto.Symbol, source, limit)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch data"})
				return
			}

			// Append source and values
			values = append(values, map[string]interface{}{
				"source": source,
				"value":  prices,
			})
		}

		// Build the response object
		response = append(response, map[string]interface{}{
			"symbol":  crypto.Symbol,
			"name":    crypto.Name,
			"values":  values,
			"feeling": trustScores[crypto.Symbol],
		})
	}

	// Log the response
	log.Printf("Historical data response: %+v\n", response)

	// Return the response
	c.JSON(http.StatusOK, response)
}
