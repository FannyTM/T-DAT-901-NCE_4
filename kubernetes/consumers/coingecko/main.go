package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "time"
    "os"
    "sync"
    "os/signal"
    "syscall"

    "github.com/IBM/sarama"
    "github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
)

// CryptoPrice represents the price structure for a cryptocurrency
type CryptoPrice struct {
    Usd float64 `json:"usd"`
}

// CoinGeckoData holds price data for Bitcoin and Ethereum, using the CryptoPrice struct for nested values
type CoinGeckoData struct {
    Bitcoin  CryptoPrice `json:"bitcoin"`
    Ethereum CryptoPrice `json:"ethereum"`
}

// type CoinGeckoData struct {
//     Prices map[string]CryptoPrice `json:"prices"`
// }

// CoinGeckoConsumer is a custom Kafka consumer structure for CoinGecko data with a ready channel
type CoinGeckoConsumer struct {
    ready chan bool
}

// Setup runs once when the consumer session is created, closing the "ready" channel to signal readiness
func (consumer *CoinGeckoConsumer) Setup(sarama.ConsumerGroupSession) error {
    close(consumer.ready)
    return nil
}

// Cleanup is called when the consumer session is terminated
func (consumer *CoinGeckoConsumer) Cleanup(sarama.ConsumerGroupSession) error {
    return nil
}

// ConsumeClaim handles messages from the Kafka topic
func (consumer *CoinGeckoConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for message := range claim.Messages() {
        var data CoinGeckoData
        // Deserialize message value into CoinGeckoData struct
        err := json.Unmarshal(message.Value, &data)
        if err != nil {
            log.Printf("Error deserializing message: %v", err)
            continue
        }

        // Prepare the data to be saved in the Clickhouse database
        records := []database.Crypto{
            {
                Symbol: "BTC",
                Name:   "Bitcoin",
                Source: "coingecko",
                Price:  data.Bitcoin.Usd,
                Timestamp: time.Now(),
            },
            {
                Symbol: "ETH",
                Name:   "Ethereum",
                Source: "coingecko",
                Price:  data.Ethereum.Usd,
                Timestamp: time.Now(),
            },
        }

        // Save the data in the Clickhouse database
        if err := database.SaveCryptoData(records); err != nil {
            log.Printf("Error saving data to Clickhouse: %v", err)
            continue
        }

        // Log received Bitcoin and Ethereum prices in USD
        fmt.Printf("Received prices - Bitcoin: %.2f USD, Ethereum: %.2f USD\n", data.Bitcoin.Usd, data.Ethereum.Usd)
        // Mark message as processed
        session.MarkMessage(message, "")
    }
    return nil
}

func main() {
    // Connect to the Clickhouse database
    // !IMPORTANT: Don't use ConnectDatabase() here, as it will migrate the database schema on every consumer start
    db := database.GetDatabase()
    if db != nil {
        log.Println("Connected to Clickhouse database")
    }

    // Defer closing the database connection
    defer database.CloseDatabase()

    // Define Kafka broker addresses, topic, and consumer group from environment variables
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

    // Instantiate the CoinGeckoConsumer with a "ready" channel
    consumer := CoinGeckoConsumer{
        ready: make(chan bool),
    }

    // Create a context with cancel for controlling shutdown
    ctx, cancel := context.WithCancel(context.Background())
    client, err := sarama.NewConsumerGroup(brokers, group, config)
    if err != nil {
        log.Fatalf("Error creating consumer group: %v", err)
    }
    defer func() {
        if err := client.Close(); err != nil {
            log.Fatalf("Error closing consumer group: %v", err)
        }
    }()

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
