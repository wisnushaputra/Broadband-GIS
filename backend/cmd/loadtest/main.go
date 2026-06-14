package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	fmt.Println("Starting Broadband GIS Load Test...")
	host := os.Getenv("WS_HOST")
	if host == "" {
		host = "localhost:8080"
	}
	u := url.URL{Scheme: "ws", Host: host, Path: "/api/v1/ws"}

	var messageCount int64
	var wg sync.WaitGroup

	numClients := 500
	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
			if err != nil {
				log.Printf("Client %d dial error: %v", clientID, err)
				return
			}
			defer c.Close()

			for {
				_, _, err := c.ReadMessage()
				if err != nil {
					return
				}
				atomic.AddInt64(&messageCount, 1)
			}
		}(i)
	}

	fmt.Printf("Spawned %d websocket clients\n", numClients)

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			count := atomic.SwapInt64(&messageCount, 0)
			fmt.Printf("Received %d messages in the last second\n", count)
		case <-interrupt:
			fmt.Println("Interrupt received, shutting down...")
			return
		}
	}
}
