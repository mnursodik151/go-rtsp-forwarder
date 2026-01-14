package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/go-rtsp-forwarder/internal/api"
	"github.com/yourusername/go-rtsp-forwarder/internal/config"
	"github.com/yourusername/go-rtsp-forwarder/internal/mediamtx"
	"github.com/yourusername/go-rtsp-forwarder/internal/stream"
)

func main() {
	log.Println("Starting RTSP Stream Forwarder Service (MediaMTX Backend)...")

	// Load configuration
	cfg := config.Load()
	log.Printf("Configuration loaded: API Port=%s, HLS Port=%s", cfg.ServerPort, cfg.HLSPort)
	log.Printf("MediaMTX: API=%s, HLS=%s", cfg.MediaMTXAPIURL, cfg.MediaMTXHLSURL)

	// Create MediaMTX client
	mtxClient := mediamtx.NewClient(cfg.MediaMTXAPIURL)

	// Wait for MediaMTX to be ready
	log.Println("Waiting for MediaMTX to be ready...")
	for i := 0; i < 60; i++ {
		if err := mtxClient.Ping(); err == nil {
			log.Println("MediaMTX is ready!")
			break
		}
		if i == 59 {
			log.Fatal("MediaMTX is not responding after 60 seconds. Make sure MediaMTX container is running.")
		}
		time.Sleep(1 * time.Second)
	}

	// Create stream manager with MediaMTX client
	streamManager := stream.NewManager(cfg, mtxClient)

	// Setup REST API
	apiHandler := api.NewHandler(streamManager)
	apiRouter := api.SetupRouter(apiHandler)

	// Setup HLS server (proxies to MediaMTX)
	hlsServer := stream.NewHLSServer(streamManager, cfg)
	hlsRouter := hlsServer.SetupHLSRouter()

	// Start servers in goroutines
	go func() {
		log.Printf("Starting REST API server on port %s", cfg.ServerPort)
		if err := http.ListenAndServe(":"+cfg.ServerPort, apiRouter); err != nil {
			log.Fatalf("REST API server error: %v", err)
		}
	}()

	go func() {
		log.Printf("Starting HLS proxy server on port %s", cfg.HLSPort)
		if err := http.ListenAndServe(":"+cfg.HLSPort, hlsRouter); err != nil {
			log.Fatalf("HLS server error: %v", err)
		}
	}()

	log.Println("All servers started successfully!")
	log.Println("")
	log.Println("API Endpoints:")
	log.Printf("  POST   http://localhost:%s/api/streams/hls - Start HLS stream", cfg.ServerPort)
	log.Printf("  GET    http://localhost:%s/api/streams - List all streams", cfg.ServerPort)
	log.Printf("  GET    http://localhost:%s/api/streams/{id} - Get stream info", cfg.ServerPort)
	log.Printf("  DELETE http://localhost:%s/api/streams/{id} - Stop stream", cfg.ServerPort)
	log.Printf("  GET    http://localhost:%s/health - Health check", cfg.ServerPort)
	log.Println("")
	log.Println("Stream Endpoints:")
	log.Printf("  HLS:   http://localhost:%s/hls/{id}/index.m3u8", cfg.HLSPort)
	log.Println("")
	log.Println("Note: Streams are powered by MediaMTX for better reliability")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")

	// Stop all streams
	for _, s := range streamManager.ListStreams() {
		log.Printf("Stopping stream: %s", s.ID)
		streamManager.StopStream(s.ID)
	}

	log.Println("Service stopped.")
}
