package mediamtx

import (
	"time"
)

// PathConfig represents the configuration for a MediaMTX path
type PathConfig struct {
	// Source RTSP URL
	Source string `json:"source"`

	// SourceProtocol specifies the protocol (automatic, udp, multicast, tcp)
	SourceProtocol string `json:"sourceProtocol,omitempty"`

	// SourceOnDemand starts the source when a client requests the stream
	SourceOnDemand bool `json:"sourceOnDemand,omitempty"`

	// RunOnDemand runs a command when a client requests the stream
	RunOnDemand string `json:"runOnDemand,omitempty"`

	// Record enables recording to file
	Record bool `json:"record,omitempty"`
}

// SourceOrReader represents a source or reader of a path
type SourceOrReader struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// PathInfo represents information about an active path
type PathInfo struct {
	// Name of the path
	Name string `json:"name"`

	// ConfName is the configuration name
	ConfName string `json:"confName"`

	// Source is the source information
	Source *SourceOrReader `json:"source,omitempty"`

	// Ready indicates if the path is ready to serve streams
	Ready bool `json:"ready"`

	// ReadyTime is when the path became ready
	ReadyTime *time.Time `json:"readyTime,omitempty"`

	// Tracks contains information about media tracks
	Tracks []string `json:"tracks,omitempty"`

	// BytesReceived is the total bytes received
	BytesReceived uint64 `json:"bytesReceived"`

	// BytesSent is the total bytes sent
	BytesSent uint64 `json:"bytesSent"`

	// Readers is the list of active readers
	Readers []SourceOrReader `json:"readers"`
}

// ReadersCount returns the number of active readers
func (p *PathInfo) ReadersCount() int {
	return len(p.Readers)
}

// GetSourceType returns the source type string
func (p *PathInfo) GetSourceType() string {
	if p.Source == nil {
		return ""
	}
	return p.Source.Type
}

// PathsList represents a list of paths
type PathsList struct {
	// ItemCount is the total number of paths
	ItemCount int `json:"itemCount"`

	// PageCount is the number of pages
	PageCount int `json:"pageCount"`

	// Items contains the path information
	Items []*PathInfo `json:"items"`
}

// PathStatus represents the status of a path
type PathStatus struct {
	Name          string
	Ready         bool
	Source        string
	BytesReceived uint64
	Readers       int
}
