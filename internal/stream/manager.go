package stream

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/yourusername/go-rtsp-forwarder/internal/config"
	"github.com/yourusername/go-rtsp-forwarder/internal/mediamtx"
)

// StreamType defines the output type for a stream
type StreamType string

const (
	StreamTypeHLS StreamType = "hls"
)

// Stream represents an active RTSP stream forwarding session
type Stream struct {
	ID        string
	RTSPURL   string
	Type      StreamType
	Status    string
	StartTime time.Time
	ctx       context.Context
	cancel    context.CancelFunc
}

// Manager handles multiple stream forwarding sessions via MediaMTX
type Manager struct {
	streams   map[string]*Stream
	mu        sync.RWMutex
	config    *config.Config
	mtxClient *mediamtx.Client
}

// NewManager creates a new stream manager
func NewManager(cfg *config.Config, mtxClient *mediamtx.Client) *Manager {
	return &Manager{
		streams:   make(map[string]*Stream),
		config:    cfg,
		mtxClient: mtxClient,
	}
}

// StartStream initiates a new stream forwarding session via MediaMTX
func (m *Manager) StartStream(id, rtspURL string, streamType StreamType) (*Stream, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if stream already exists
	if _, exists := m.streams[id]; exists {
		return nil, fmt.Errorf("stream with ID %s already exists", id)
	}

	// Check concurrent stream limit
	if len(m.streams) >= m.config.MaxConcurrentStreams {
		return nil, fmt.Errorf("maximum concurrent streams limit reached (%d)", m.config.MaxConcurrentStreams)
	}

	ctx, cancel := context.WithCancel(context.Background())

	stream := &Stream{
		ID:        id,
		RTSPURL:   rtspURL,
		Type:      streamType,
		Status:    "starting",
		StartTime: time.Now(),
		ctx:       ctx,
		cancel:    cancel,
	}

	// Add path to MediaMTX
	pathConfig := mediamtx.PathConfig{
		Source:         rtspURL,
		SourceProtocol: "tcp", // Use TCP for reliability
		SourceOnDemand: false, // Start immediately
		Record:         false, // No recording
	}

	if err := m.mtxClient.AddPath(id, pathConfig); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to add path to MediaMTX: %w", err)
	}

	m.streams[id] = stream
	stream.Status = "running"

	log.Printf("Started %s stream: %s (RTSP: %s) via MediaMTX", streamType, id, rtspURL)

	// Start monitoring the stream health
	go m.monitorStream(stream)

	return stream, nil
}

// StopStream stops an active stream
func (m *Manager) StopStream(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	stream, exists := m.streams[id]
	if !exists {
		return fmt.Errorf("stream with ID %s not found", id)
	}

	// Cancel context to stop monitoring
	stream.cancel()

	// Remove path from MediaMTX
	if err := m.mtxClient.RemovePath(id); err != nil {
		log.Printf("Warning: failed to remove path from MediaMTX for stream %s: %v", id, err)
	}

	delete(m.streams, id)
	log.Printf("Stopped stream: %s", id)

	return nil
}

// GetStream retrieves stream information
func (m *Manager) GetStream(id string) (*Stream, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stream, exists := m.streams[id]
	if !exists {
		return nil, fmt.Errorf("stream with ID %s not found", id)
	}

	return stream, nil
}

// ListStreams returns all active streams
func (m *Manager) ListStreams() []*Stream {
	m.mu.RLock()
	defer m.mu.RUnlock()

	streams := make([]*Stream, 0, len(m.streams))
	for _, stream := range m.streams {
		streams = append(streams, stream)
	}

	return streams
}

// monitorStream periodically checks stream health via MediaMTX API
func (m *Manager) monitorStream(stream *Stream) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.ctx.Done():
			// Stream was stopped
			return
		case <-ticker.C:
			// Check stream status in MediaMTX
			pathInfo, err := m.mtxClient.GetPath(stream.ID)
			if err != nil {
				log.Printf("Warning: failed to get path info for stream %s: %v", stream.ID, err)
				stream.Status = "error"
				continue
			}

			if pathInfo.Ready {
				stream.Status = "running"
			} else {
				stream.Status = "connecting"
			}

			// Log stream statistics
			if pathInfo.BytesReceived > 0 {
				log.Printf("Stream %s: %d bytes received, %d readers",
					stream.ID, pathInfo.BytesReceived, pathInfo.ReadersCount())
			}
		}
	}
}
