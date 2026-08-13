package scrapers

import (
	"context"
	"log"

	"t-dat-901/scraper/utils"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

const MaxNews = 5

// Handle Error
func ErrorHandling(err error, cancels ...context.CancelFunc) {
	if err != nil {
		log.Printf("_/!\\_/!\\_ Error: %v", err)
		for _, cancel := range cancels {
			if cancel != nil {
				cancel()
			}
		}
	}
}

// Run scrapping actions
func RunChromedpAction(scrapCtx context.Context, cancel context.CancelFunc, actions ...chromedp.Action) error {
	err := chromedp.Run(scrapCtx, actions...)
	ErrorHandling(err, cancel)

	return err
}

// Get text from html nodes
func ExtractTextFromNodes(ctx context.Context, nodes []*cdp.Node) (string, error) {
	// Exlcude useless element text
	excludedItems := []string{"Les Dernières Nouvelles", "Bitcoin Gaming Picks"}
	
	var nodeContent string
	var readNodeContent string
	var err error

	for _, node := range nodes {
		// Get html tree path
		xPath := node.FullXPath()
		// Get node text content by html tree path
		err = chromedp.Run(
			ctx,
			chromedp.TextContent(xPath, &readNodeContent),
		)
		ErrorHandling(err)
		// If node text is not in excluded items
		if !utils.IsInSlice(&excludedItems, readNodeContent) {
			nodeContent = nodeContent + readNodeContent + "\n"
		}		
	}

	return nodeContent, err
}
