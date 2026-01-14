package api

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// SetupRouter configures all API routes
func SetupRouter(handler *Handler) *mux.Router {
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api").Subrouter()

	// Stream management endpoints
	api.HandleFunc("/streams", handler.ListStreams).Methods("GET")
	api.HandleFunc("/streams/{stream_id}", handler.GetStream).Methods("GET")
	api.HandleFunc("/streams/{stream_id}", handler.StopStream).Methods("DELETE")
	api.HandleFunc("/streams/hls", handler.StartHLSStream).Methods("POST")

	// Health check
	router.HandleFunc("/health", handler.HealthCheck).Methods("GET")

	// Logging middleware
	router.Use(loggingMiddleware)

	return router
}

// loggingMiddleware logs all HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s from %s", r.Method, r.RequestURI, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
