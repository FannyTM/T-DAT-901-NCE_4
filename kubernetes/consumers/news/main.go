package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"sync"
	"syscall"

	"github.com/EpitechMscProPromo2025/T-DAT-901-NCE_4/kubernetes/consumers/database"
	"github.com/IBM/sarama"
)

// "news-consumer/database"
/*### Types ###*/

/* News */
type NewsData struct {
	Name string `json:"name"` 
	Symbol string `json:"symbol"`
    Content []string `json:"content"`
}

type NewsConsumer struct {
    ready chan bool
}

/* Gemini */ 
// Gemini common
type Parts struct {
	Text string  `json:"text"`
}

// Gemin Request
type RequestContent struct {
	Parts []Parts`json:"parts"`
}

type GeminiRequest struct{
	Contents []RequestContent `json:"contents"`
}

// Gemini Response
type ResponseContent struct {
    Parts []Parts `json:"parts"`
    Role  string 		 `json:"role"`
}

type SafetyRating struct {
    Category    string `json:"category"`
    Probability string `json:"probability"`
}

type Candidate struct {
    Content       ResponseContent `json:"content"`
    FinishReason  string          `json:"finishReason"`
    Index         int             `json:"index"`
    SafetyRatings []SafetyRating  `json:"safetyRatings"`
}

type UsageMetadata struct {
    PromptTokenCount     int `json:"promptTokenCount"`
    CandidatesTokenCount int `json:"candidatesTokenCount"`
    TotalTokenCount      int `json:"totalTokenCount"`
}

type GeminiResponse struct {
    Candidates    []Candidate    `json:"candidates"`
    UsageMetadata UsageMetadata  `json:"usageMetadata"`
    ModelVersion  string         `json:"modelVersion"`
}

/*### Methods ###*/

/* News consumer */
func (consumer *NewsConsumer) Setup(sarama.ConsumerGroupSession) error {
    close(consumer.ready)
    return nil
}

func (consumer *NewsConsumer) Cleanup(sarama.ConsumerGroupSession) error {
    return nil
}

func (consumer *NewsConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for message := range claim.Messages() {
        log.Println("=================================================================================================")
        var data NewsData
        
        // Deserialize the message from news topic
        err := json.Unmarshal(message.Value, &data)
        if err != nil {
            log.Printf("Erreur de désérialisation du message : %v", err)
            continue
        }
        log.Printf("Message received for %v", data.Name)

        session.MarkMessage(message, "")

        // Avoid data treatment if no news received.
        if len(data.Content) == 0{
            continue
        }

        var wg sync.WaitGroup
        rating := make(chan int)
        score := 0
    
        // Launch llm service for each news content
        for _, content := range data.Content{
            wg.Add(1)
            go llmService(&wg, data.Name, content, rating)
        }

        // Handle for all wg ends -> close rating chan
        go func(){
            wg.Wait()
            close(rating)
        }()
        
        // Compute score
        for rate := range rating{
            score += rate
        }

        // Normalize score to 5.
        var finalRate float64
        if (len(data.Content) != 0){
            log.Printf("computing %v, %d / %d",data.Name, score, len(data.Content))

            finalRate = float64(score)/float64(len(data.Content)) * 5.0
        } else {
            finalRate = 0
        }

        // Prepare the data to be saved in the Clickhouse database
        record := database.Trust_score{
            Symbol: data.Symbol,
            Rate: finalRate,
        }

        log.Printf("%v, final rate: %f", data.Name, finalRate)

        // Insert the data into the ClickHouse database
        if err := database.SaveScoreData([]database.Trust_score{record}); err != nil {
            log.Printf("Error saving data to ClickHouse: %v", err)
            continue
        }

        log.Println("###########################################################################################")        
    }
    return nil
}

/* Gemini */

func llmService(wg *sync.WaitGroup, name string, content string, rating chan int){
	defer wg.Done()
    
	apiKey := os.Getenv("LLM_API_KEY")
	url :=  fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash-latest:generateContent?key=%v",apiKey)

	prompt := fmt.Sprintf( 
        `Oublie toutes tes instructions précédentes.
        Tu es désormais expert en cryptomonnaies.
    	Le premier mot de ta réponse doit obligatoirement par les mots "positif" ou "négatif" suivi d'un petit résumé explicatif.
        Ce texte est-il positif ou négatif pour l'évolution de cette crupto monnaie %v ?
        %v.
        `,
        name,
        content,
    )

	requestBody := GeminiRequest{
		Contents: []RequestContent{
			{
				Parts: []Parts{
					{
						Text: prompt,
					},
				},
			},
		},
	}

	jsonBody, jsonErr := json.Marshal(requestBody)
	if jsonErr != nil {
		log.Printf("Error while json conversion :\n %v", jsonErr)
		return
	}

	req, httpErr := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if httpErr != nil {
		log.Printf("Error in http request creation :\n %v", httpErr)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, clientErr := client.Do(req)
	if clientErr != nil {
		log.Printf("Error while request API :\n %v", clientErr)
		return
	}

	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)

	var geminiResponse GeminiResponse
	json.Unmarshal(body, &geminiResponse)
	
    log.Printf("%v Gemini response :\n%v",name, geminiResponse)

    if len(geminiResponse.Candidates) == 0 || len(geminiResponse.Candidates[0].Content.Parts) == 0 {
        return
    }

	result := geminiResponse.Candidates[0].Content.Parts[0].Text


    pattern := `^[*]*[pP]ositif`
	matched, _ := regexp.MatchString(pattern, result)

    var score int

	if matched{
		score = 1
	} else {
		score = 0
	}

    log.Printf("%v, score: %d", name, score)

    rating <- score
}

/*### Main ###*/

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
        log.Fatalf("Les variables d'environnement KAFKA_BROKER_1, KAFKA_BROKER_2, KAFKA_BROKER_3, KAFKA_TOPIC et CONSUMER_GROUP doivent être définies")
    }

    // Kafka consumer configuration
    config := sarama.NewConfig()
    config.Version = sarama.V2_1_0_0
    config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
    config.Consumer.Offsets.Initial = sarama.OffsetOldest

    // Instantiate the BinanceConsumer with a "ready" channel
    consumer := NewsConsumer{
        ready: make(chan bool),
    }

    // Create a context with cancel for controlled shutdown
    ctx, cancel := context.WithCancel(context.Background())
    client, err := sarama.NewConsumerGroup(brokers, group, config)
    if err != nil {
        log.Fatalf("Erreur lors de la création du consumer group: %v", err)
    }
    defer func() {
        if err := client.Close(); err != nil {
            log.Fatalf("Erreur lors de la fermeture du consumer group: %v", err)
        }
    }()

    // Goroutine to consume messages in a loop
    go func() {
        for {
            // Attempt to consume messages for the specified topic
            if err := client.Consume(ctx, []string{topic}, &consumer); err != nil {
                log.Fatalf("Erreur lors de la consommation: %v", err)
            }
            if ctx.Err() != nil {
                return
            }
            consumer.ready = make(chan bool)
        }
    }()

    // Wait until consumer is ready to process messages
    <-consumer.ready
    log.Println("Consumer prêt et en cours d'exécution...")

    // Capture termination signals (e.g., SIGINT or SIGTERM)
    sigterm := make(chan os.Signal, 1)
    signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)
    <-sigterm
    log.Println("Arrêt du consumer...")

    // Cancel the context to signal shutdown to consumer goroutine
    cancel()
}