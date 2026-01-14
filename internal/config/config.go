package config

import (
	"log"
	"os"
	"strconv"
)

// Config holds the application configuration
type Config struct {
	// Server settings
	ServerPort string

	// HLS settings
	HLSPort string

	// Stream settings
	MaxConcurrentStreams int

	// MediaMTX settings
	MediaMTXAPIURL   string // MediaMTX API endpoint
	MediaMTXHLSURL   string // MediaMTX HLS endpoint
	MediaMTXRTSPPort string // MediaMTX RTSP port
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		ServerPort:           getEnv("SERVER_PORT", "8080"),
		HLSPort:              getEnv("HLS_PORT", "8081"),
		MaxConcurrentStreams: getEnvAsInt("MAX_CONCURRENT_STREAMS", 100),

		// MediaMTX settings
		MediaMTXAPIURL:   getEnv("MEDIAMTX_API_URL", "http://localhost:9997"),
		MediaMTXHLSURL:   getEnv("MEDIAMTX_HLS_URL", "http://localhost:8888"),
		MediaMTXRTSPPort: getEnv("MEDIAMTX_RTSP_PORT", "8554"),
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt retrieves an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Invalid integer value for %s: %v, using default %d", key, err, defaultValue)
		return defaultValue
	}
	return value
}

// getEnvAsBool retrieves an environment variable as a boolean or returns a default value
func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		log.Printf("Invalid boolean value for %s: %v, using default %t", key, err, defaultValue)
		return defaultValue
	}
	return value
}
