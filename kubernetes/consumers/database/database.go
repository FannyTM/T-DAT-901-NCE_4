package database

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"gorm.io/driver/clickhouse"
	"gorm.io/gorm"
)

// Price represents the data structure of the cryptocurrency price
type Crypto struct {
	ID        uint      `gorm:"primaryKey"`
	Symbol	  string    `gorm:"index"`
	Name      string    `gorm:"index"`
	Source	  string    `gorm:"index"` // here binance or coingecko
	Price     float64   
	Timestamp time.Time `gorm:"autoCreateTime"`
}

// Trust_score represents the data structure of the cryptocurrency trust score
type Trust_score struct {
	gorm.Model
	Rate 	   float64 
	Symbol     string  `gorm:"index"`
}

var (
	db   *gorm.DB
	once sync.Once
)

func ConnectDatabase() *gorm.DB {
	// Once is used to make sure the database is initialized only once even if multiple goroutines call ConnectDatabase
	once.Do(func() {
		// Check if the CLICKHOUSE_URL environment variable is set
		dsn := os.Getenv("CLICKHOUSE_DSN")
		if dsn == "" {
			log.Fatalf("La variable d'environnement CLICKHOUSE_DSN doit être définie")
		}

		// Connect to the Clickhouse database
		var err error
		db, err = gorm.Open(clickhouse.Open(dsn), &gorm.Config{
			// If you want singular table names
			
			// NamingStrategy: schema.NamingStrategy{
			// 	SingularTable: true,
			// },
		})
		if err != nil {
			log.Fatalf("Impossible de se connecter à la base de données Clickhouse: %v", err)
		}

		// Create the table if it does not exist and auto-migrate the structure
		if err := db.AutoMigrate(&Crypto{}, &Trust_score{}); err != nil {
			log.Fatalf("Impossible de créer les tables: %v", err)
		}
		log.Println("Connexion à la base de données Clickhouse établie")
	})

	return db
}

// GetDatabase returns the database connection
func GetDatabase() *gorm.DB {
	if db == nil {
		return ConnectDatabase()
	}
	return db
}

// SaveCryptoData saves a slice of Crypto records to the database
func SaveCryptoData(records []Crypto) error {
	db := GetDatabase()
	if db == nil {
		return fmt.Errorf("Impossible de se connecter à la base de données")
	}

	// Bulk insert of records
	if err := db.Create(&records).Error; err != nil {
		log.Printf("Erreur lors de l'enregistrement des données dans la base de données: %v", err)
		return err
	}
	log.Println("Les données ont été enregistrées avec succès dans la base de données")
	return nil
}

// SaveCryptoData saves a slice of Crypto records to the database
func SaveScoreData(records []Trust_score) error {
	db := GetDatabase()
	if db == nil {
		return fmt.Errorf("Impossible de se connecter à la base de données")
	}

	// Bulk insert of records
	if err := db.Create(&records).Error; err != nil {
		log.Printf("Erreur lors de l'enregistrement des données dans la base de données: %v", err)
		return err
	}
	log.Println("Les données ont été enregistrées avec succès dans la base de données")
	return nil
}

// CloseDatabase closes the database connection
func CloseDatabase() {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			log.Printf("Erreur lors de la récupération de l'instance de la base de données: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Printf("Erreur lors de la fermeture de la base de données: %v", err)
		} else {
			log.Println("Connexion à la base de données fermée avec succès")
		}
	}
}