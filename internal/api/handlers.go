package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yourusername/go-rtsp-forwarder/internal/stream"
)

// Handler manages HTTP API requests
type Handler struct {
	streamManager *stream.Manager
}

// NewHandler creates a new API handler
func NewHandler(sm *stream.Manager) *Handler {
	return &Handler{
		streamManager: sm,
	}
}

// StartStreamRequest represents the request body for starting a stream
type StartStreamRequest struct {
	StreamID string `json:"stream_id"`
	RTSPURL  string `json:"rtsp_url"`
}

// StreamResponse represents the response for stream operations
type StreamResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

// StartHLSStream handles POST /api/streams/hls
func (h *Handler) StartHLSStream(w http.ResponseWriter, r *http.Request) {
	var req StartStreamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.StreamID == "" || req.RTSPURL == "" {
		respondError(w, http.StatusBadRequest, "stream_id and rtsp_url are required")
		return
	}

	stream, err := h.streamManager.StartStream(req.StreamID, req.RTSPURL, stream.StreamTypeHLS)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, "HLS stream started successfully", map[string]interface{}{
		"stream_id":    stream.ID,
		"type":         stream.Type,
		"status":       stream.Status,
		"playlist_url": "http://localhost:8081/hls/" + stream.ID + "/index.m3u8",
	})
}

// StopStream handles DELETE /api/streams/{stream_id}
func (h *Handler) StopStream(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["stream_id"]

	if streamID == "" {
		respondError(w, http.StatusBadRequest, "stream_id is required")
		return
	}

	if err := h.streamManager.StopStream(streamID); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, "Stream stopped successfully", nil)
}

// GetStream handles GET /api/streams/{stream_id}
func (h *Handler) GetStream(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["stream_id"]

	if streamID == "" {
		respondError(w, http.StatusBadRequest, "stream_id is required")
		return
	}

	stream, err := h.streamManager.GetStream(streamID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, "Stream found", map[string]interface{}{
		"stream_id":  stream.ID,
		"rtsp_url":   stream.RTSPURL,
		"type":       stream.Type,
		"status":     stream.Status,
		"start_time": stream.StartTime,
	})
}

// ListStreams handles GET /api/streams
func (h *Handler) ListStreams(w http.ResponseWriter, r *http.Request) {
	streams := h.streamManager.ListStreams()

	streamList := make([]map[string]interface{}, 0, len(streams))
	for _, s := range streams {
		streamList = append(streamList, map[string]interface{}{
			"stream_id":  s.ID,
			"rtsp_url":   s.RTSPURL,
			"type":       s.Type,
			"status":     s.Status,
			"start_time": s.StartTime,
		})
	}

	respondSuccess(w, http.StatusOK, "Streams retrieved successfully", map[string]interface{}{
		"streams": streamList,
		"count":   len(streamList),
	})
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondSuccess(w, http.StatusOK, "Service is healthy", map[string]interface{}{
		"status": "ok",
	})
}

// respondSuccess sends a success JSON response
func respondSuccess(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := StreamResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

// respondError sends an error JSON response
func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Success: false,
		Error:   message,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding error response: %v", err)
	}
}
