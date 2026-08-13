package scrapers

import (
	"context"
	"log"
	"sync"
	"t-dat-901/scraper/utils"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
	"golang.org/x/exp/rand"
)

func ReadETH(ctx context.Context) []string {
	log.Println("########## Start Ethereum scrapping ##########")
	url := "https://journalducoin.com/ethereum/"

    newsUrlsList := []string{}

	// Context creation
	scrapCtx, scrapCancel := context.WithTimeout(context.Background(), 60*time.Second)
	scrapCtx,_ = chromedp.NewContext(scrapCtx)
	defer scrapCancel()

	// Survey main context
	go func(){
		<- ctx.Done()
		scrapCancel()
	}()


	var nodes []*cdp.Node

	// Scrap all new link
	RunChromedpAction(
		scrapCtx,
		scrapCancel,
		chromedp.Navigate(url),
		chromedp.Nodes("h3 a", &nodes, chromedp.ByQueryAll),
	)

	// Extract link from <a>
	for _, node := range nodes {
		var href string
		href, _ = node.Attribute("href")
		
		if(!utils.IsInSlice(&newsUrlsList, href)){
			newsUrlsList = append(newsUrlsList, href)
		}
	}

	// Full new content
	newsContent := []string{}
	// Create collecting sprapping results channel
	results := make(chan string, MaxNews)

	var wg sync.WaitGroup

	for i := 0; i < len(newsUrlsList) && i < MaxNews; i++ {	

		// Get article content
		newsURL := newsUrlsList[i]
		
		// Add task to wait group
		wg.Add(1)
		// Scrap news url
		go scrapEthURL(newsURL, ctx, scrapCtx, &wg, &results)
	}

	// Handling result closure when all WaitGroup routines will be done
	go func(){
		wg.Wait()
		close(results)
	}()

	// Add result to newsContent
	for content := range results {
		newsContent = append(newsContent, content)
	}
	log.Printf("---------- Ethereum scrapping, %d result----------", len(newsContent))

	return newsContent
}

func scrapEthURL(url string, ctx context.Context, scrapCtx context.Context, wg *sync.WaitGroup, results *chan string){
	// Remove ended task from wait group
	defer wg.Done()

	log.Printf("Get data from : %v", url)

	// Task subcontext creation
	taskCtx, taskCancel := chromedp.NewContext(scrapCtx)
	defer taskCancel()
	
	// Survey main context
	go func(){
		<- ctx.Done()
		taskCancel()
	}()

	// Current news content
	var currentContent string

	// Elements content
	var titleContent string
	var textNodes []*cdp.Node
	
	// Get data from selectors
	RunChromedpAction(
		taskCtx,
		taskCancel,
		chromedp.EmulateViewport(1920, 1080),
		chromedp.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond),
		chromedp.Navigate(url),
		chromedp.TextContent("h1", &titleContent, chromedp.ByQuery),
		chromedp.Nodes(".content p", &textNodes, chromedp.ByQueryAll),
	)

	// Get h1 & strong data
	currentContent = currentContent + titleContent + "\n"
	
	// Get p data
	data, err := ExtractTextFromNodes(taskCtx, textNodes)
	ErrorHandling(err, taskCancel)
	currentContent = currentContent + data
	
	if currentContent != "" {
		*results <- currentContent
	}

	log.Printf("Scrapped eth ended on: \n %s", url)
}
