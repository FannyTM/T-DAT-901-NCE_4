package router

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"t-dat-901/scraper/scrapers"
)

type Newsdata struct {
	Name string `json:"name"` 
	Symbol string `json:"symbol"`
	Content []string `json:"content"`
}

func home(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w, "Helle world ! i love %s !", r.URL.Path[1:])
}

func kenobi(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w, "General Kenobi !")
}

func scrap(ctx context.Context, w http.ResponseWriter, r *http.Request){	
	switch r.URL.Query().Get("crypto"){
		// Bitcoin param
		case "btc":
			log.Println("-----> Received btc scrap request")

			if scrappedData := scrapers.ReadBTC(ctx); scrappedData != nil {
				// Add []string result to NewsData struct for json conversion
				newsData := Newsdata{
					Name: "bitcoin",
					Symbol: "BTC",
					Content: scrappedData,
				}
				
				w.Header().Set("Content-Type", "application/json")
				// Convert to json and send response
				if err := json.NewEncoder(w).Encode(newsData); err != nil {
					http.Error(w, "Internal error encoding json", http.StatusInternalServerError)
					return
				}
			} else {
				w.WriteHeader(http.StatusRequestTimeout)
				fmt.Fprintln(w, "Error timeout !")
			}
		case "eth":
			log.Println("-----> Received btc scrap request")
			
			if scrappedData := scrapers.ReadETH(ctx); scrappedData != nil {
				// Add []string result to NewsData struct for json conversion
				newsData := Newsdata{
					Name: "ethereum",
					Symbol: "ETH",
					Content: scrappedData,
				}
				
				w.Header().Set("Content-Type", "application/json")
				// Convert to json and send response
				if err := json.NewEncoder(w).Encode(newsData); err != nil {
					http.Error(w, "Internal error encoding json", http.StatusInternalServerError)
					return
				}
			} else {
				w.WriteHeader(http.StatusRequestTimeout)
				fmt.Fprintln(w, "Error timeout !")
			}
		// No param
		case "":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintln(w, "Missing parameter: crypto")
			return
		// Not supported crypto
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintln(w, "Crypto not found !")
	}
}

func Setup(ctx context.Context){
	http.HandleFunc("/", home)
	http.HandleFunc("/hello-there", kenobi)
	http.HandleFunc("/scrap", func(w http.ResponseWriter, r *http.Request) {
		scrap(ctx, w, r)
	})
}
