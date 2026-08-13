package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "strconv"
    "strings"
    "time"
    "os"
    "sync"
    "os/signal"
    "syscall"

	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
	"github.com/IBM/sarama"
)

// BinanceData represents the structure for a Binance cryptocurrency data message
type BinanceData struct {
    Symbol string `json:"symbol"` // cryptocurrency symbol (e.g., BTC, ETH)
    Price  string `json:"price"`  // price as a string to handle large precision
}

// BinanceConsumer is a custom consumer structure for handling Binance data messages
type BinanceConsumer struct {
    ready chan bool
}

// Setup runs when the consumer session is created, closing the "ready" channel to signal readiness
func (consumer *BinanceConsumer) Setup(sarama.ConsumerGroupSession) error {
    close(consumer.ready)
    return nil
}

// Cleanup is called when the consumer session is terminated
func (consumer *BinanceConsumer) Cleanup(sarama.ConsumerGroupSession) error {
    return nil
}

// ConsumeClaim processes messages from the Kafka topic
func (consumer *BinanceConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for message := range claim.Messages() {
        var data BinanceData
        // Deserialize the message value into a BinanceData struct
        err := json.Unmarshal(message.Value, &data)
        if err != nil {
            log.Printf("Error deserializing message: %v", err)
            continue
        }

        // Filter for specific cryptocurrency symbols
        if data.Symbol == "BTCUSDT" || data.Symbol == "ETHUSDT" {
            // Transform symbol and format price as a float
            symbol := strings.Replace(data.Symbol, "USDT", "", 1)
            // Set the name of the cryptocurrency
            name := "Bitcoin"
            if symbol == "ETH" {
                name = "Ethereum"
            }
            
            // Parse the price as a float
            price, err := strconv.ParseFloat(data.Price, 64)
            if err != nil {
                log.Printf("Error parsing price: %v", err)
                continue
            }
            
            // Prepare the data to be saved in the Clickhouse database
            record := database.Crypto{
                Symbol: symbol,
                Name: name,
                Source: "binance",
                Price: price,
                Timestamp: time.Now(),
            }

            // Insert the data into the ClickHouse database
            if err := database.SaveCryptoData([]database.Crypto{record}); err != nil {
                log.Printf("Error saving data to ClickHouse: %v", err)
                continue
            }

            // Log the processed message
            fmt.Printf("Received price - %s: %.2f USD\n", name, price)
        }
        // Mark message as processed
        session.MarkMessage(message, "")
    }
    return nil
}

func main() {
    // Connect to the ClickHouse database
    // !IMPORTANT: Don't use ConnectDatabase() here, as it will migrate the database schema on every consumer start
    db := database.GetDatabase()
    if db != nil {
        log.Println("Connected to ClickHouse database")
    }

    // Defer closing the database connection
    defer database.CloseDatabase()

    // Define Kafka brokers, topic, and consumer group from environment variables
    brokers := []string{
        os.Getenv("KAFKA_BROKER_1_NAMESPACE"),
        os.Getenv("KAFKA_BROKER_2_NAMESPACE"),
        os.Getenv("KAFKA_BROKER_3_NAMESPACE"),
    }
    topic := os.Getenv("KAFKA_TOPIC")
    group := os.Getenv("CONSUMER_GROUP")

    // Validate required environment variables
    if brokers[0] == "" || brokers[1] == "" || brokers[2] == "" || topic == "" || group == "" {
        log.Fatalf("Environment variables KAFKA_BROKER_1, KAFKA_BROKER_2, KAFKA_BROKER_3, KAFKA_TOPIC, and CONSUMER_GROUP must be set")
    }

    // Kafka consumer configuration
    config := sarama.NewConfig()
    config.Version = sarama.V2_1_0_0
    config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
    config.Consumer.Offsets.Initial = sarama.OffsetOldest

    // Instantiate the BinanceConsumer with a "ready" channel
    consumer := BinanceConsumer{
        ready: make(chan bool),
    }

    // Create a context with cancel for controlled shutdown
    ctx, cancel := context.WithCancel(context.Background())
    client, err := sarama.NewConsumerGroup(brokers, group, config)
    if err != nil {
        log.Fatalf("Error creating consumer group: %v", err)
    }
    
    // Start the consumer goroutine
    wg := &sync.WaitGroup{}
    // Increment the wait group to wait for the consumer goroutine
    wg.Add(1)
    go func() {
        // Defer the wait group to signal completion
        defer wg.Done()
        for {
            // Attempt to consume messages for the specified topic
            if err := client.Consume(ctx, []string{topic}, &consumer); err != nil {
                log.Fatalf("Error consuming messages: %v", err)
            }
            if ctx.Err() != nil {
                return
            }
            // Signal the consumer is ready to process messages
            consumer.ready = make(chan bool)
        }
    }()

    // Wait until consumer is ready to process messages
    <-consumer.ready
    log.Println("Consumer is ready and running...")

    // Capture termination signals (e.g., SIGINT or SIGTERM)
    sigterm := make(chan os.Signal, 1)
    signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)
    // Wait for termination signal or context cancellation
    select {
    case <-ctx.Done():
        log.Println("Terminating: context cancelled")
    case <-sigterm:
        log.Println("Terminating: signal received")
    }
    cancel()
    // Wait for the consumer goroutine to complete
    wg.Wait()
    if err = client.Close(); err != nil {
        log.Fatalf("Error closing consumer group: %v", err)
    }
}
