package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"t-dat-901/scraper/router"
)


func main(){
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	var wg sync.WaitGroup

	// Server routine
	wg.Add(1)
	go startServer(ctx, &wg)

	// Interrup signals chan
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// Survey interrupt signals
	go func(){	
		<-sigs
		log.Println("Interrup signal received, Stopping server")

		// Cancel context
		cancel()
		
		log.Println("Waiting for all routines to end...")
		wg.Wait()
	}()

	<-ctx.Done()
}

func startServer(ctx context.Context, wg *sync.WaitGroup){
	defer wg.Done()
		
	// Set app router
	router.Setup(ctx)

	log.Println("Starting server")

	port := 8080
	
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", port),
	}

	go func(){
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed{
			log.Printf("Server error: %v\n", err)
		}
	}()

	log.Printf("Server listen at port %d\n", port)

	<-ctx.Done()

	// Propely stop server
    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer shutdownCancel()
    if err := srv.Shutdown(shutdownCtx); err != nil {
        log.Printf("Error while stopping server : %v\n", err)
    } else {
		log.Println("Server has been properly stopped")
	}
}
