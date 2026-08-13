package repositories

import (
	"log"

	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
	"gorm.io/gorm"
)

// FetchCryptoDataHistoryBySource fetches historical data for a specific cryptocurrency and source
func FetchCryptoDataHistoryBySource(db *gorm.DB, symbol string, source string, limit int) ([]float64, error) {
	var data []database.Crypto
	var prices []float64

	// Query the database for the specific symbol and source
	if err := db.Where("symbol = ?", symbol).
		Where("source = ?", source).
		Order("timestamp desc").
		Limit(limit).
		Find(&data).Error; err != nil {
		log.Printf("Error fetching data for symbol %s and source %s: %v", symbol, source, err)
		return nil, err
	}

	// Extract prices from the fetched data
	for _, record := range data {
		prices = append(prices, record.Price)
	}

	return prices, nil
}

// FetchTrustScores retrieves trust scores for the given symbols
func FetchTrustScores(db *gorm.DB, symbols []string) (map[string]float64, error) {
	var trustScores []database.Trust_score

	// Effectuer la requête
	if err := db.Unscoped().
		Where("symbol IN ?", symbols).
		Order("created_at desc").
		Find(&trustScores).Error; err != nil {
		log.Println("Error fetching trust scores:", err)
		return nil, err
	}

	// Collecter les trust scores dans une map
	trustScoreData := make(map[string]float64)
	for _, score := range trustScores {
		trustScoreData[score.Symbol] = score.Rate
	}

	return trustScoreData, nil
}
