package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"fleet-agent/internal/client"
	"fleet-agent/internal/jobs"
	"fleet-agent/internal/system"
)

var (
	enrollToken = flag.String("token", "", "Enrollment token")
	serverURL   = flag.String("server", "http://localhost:3000", "Server URL")
)

func main() {
	flag.Parse()

	// Handle graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down...")
		cancel()
	}()

	if *enrollToken != "" {
		log.Println("Starting enrollment...")
		err := client.Enroll(ctx, *serverURL, *enrollToken)
		if err != nil {
			log.Fatalf("Enrollment failed: %v", err)
		}
		log.Println("Enrollment successful. Restart without -token to run normally.")
		return
	}

	config, err := client.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	wsClient := client.NewWSClient(config)
	if err := wsClient.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer wsClient.Close()

	// Start Heartbeat
	go system.StartHeartbeat(ctx, wsClient)

	// Listen for jobs
	go jobs.StartWorkerPool(ctx, wsClient)

	<-ctx.Done()
	log.Println("Agent stopped.")
}
