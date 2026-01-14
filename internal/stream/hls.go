package stream

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gorilla/mux"
	"github.com/yourusername/go-rtsp-forwarder/internal/config"
)

// HLSServer serves HLS content by proxying to MediaMTX
type HLSServer struct {
	manager *Manager
	config  *config.Config
	proxy   *httputil.ReverseProxy
}

// NewHLSServer creates a new HLS server
func NewHLSServer(manager *Manager, cfg *config.Config) *HLSServer {
	// Parse MediaMTX HLS URL
	targetURL, err := url.Parse(cfg.MediaMTXHLSURL)
	if err != nil {
		log.Fatalf("Failed to parse MediaMTX HLS URL: %v", err)
	}

	// Create reverse proxy to MediaMTX
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	return &HLSServer{
		manager: manager,
		config:  cfg,
		proxy:   proxy,
	}
}

// ServeHLS proxies HLS requests to MediaMTX
func (h *HLSServer) ServeHLS(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["stream_id"]
	fileName := vars["file"]

	if streamID == "" {
		http.Error(w, "stream_id is required", http.StatusBadRequest)
		return
	}

	// Verify stream exists in our manager
	_, err := h.manager.GetStream(streamID)
	if err != nil {
		http.Error(w, "Stream not found", http.StatusNotFound)
		return
	}

	// Modify request to point to MediaMTX path
	r.URL.Path = fmt.Sprintf("/%s/%s", streamID, fileName)
	r.Host = ""

	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Proxy to MediaMTX
	h.proxy.ServeHTTP(w, r)
}

// SetupHLSRouter configures HLS routes
func (h *HLSServer) SetupHLSRouter() *mux.Router {
	router := mux.NewRouter()

	// HLS file serving
	router.HandleFunc("/hls/{stream_id}/{file}", h.ServeHLS).Methods("GET", "OPTIONS")

	// Add logging middleware
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("HLS: %s %s from %s", r.Method, r.RequestURI, r.RemoteAddr)
			next.ServeHTTP(w, r)
		})
	})

	return router
}
