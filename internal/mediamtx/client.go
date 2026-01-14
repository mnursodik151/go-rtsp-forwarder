package mediamtx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client manages communication with MediaMTX API
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new MediaMTX API client
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// AddPath adds a new RTSP source path to MediaMTX
func (c *Client) AddPath(name string, config PathConfig) error {
	url := fmt.Sprintf("%s/v3/config/paths/add/%s", c.BaseURL, name)

	payload, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal path config: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("MediaMTX API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// RemovePath removes a path from MediaMTX
func (c *Client) RemovePath(name string) error {
	url := fmt.Sprintf("%s/v3/config/paths/delete/%s", c.BaseURL, name)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("MediaMTX API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetPath retrieves information about a specific path
func (c *Client) GetPath(name string) (*PathInfo, error) {
	url := fmt.Sprintf("%s/v3/paths/get/%s", c.BaseURL, name)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("path not found: %s", name)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MediaMTX API error (status %d): %s", resp.StatusCode, string(body))
	}

	var pathInfo PathInfo
	if err := json.NewDecoder(resp.Body).Decode(&pathInfo); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &pathInfo, nil
}

// ListPaths retrieves all active paths
func (c *Client) ListPaths() (*PathsList, error) {
	url := fmt.Sprintf("%s/v3/paths/list", c.BaseURL)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MediaMTX API error (status %d): %s", resp.StatusCode, string(body))
	}

	var pathsList PathsList
	if err := json.NewDecoder(resp.Body).Decode(&pathsList); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &pathsList, nil
}

// Ping checks if MediaMTX is responsive
func (c *Client) Ping() error {
	url := fmt.Sprintf("%s/v3/config/global/get", c.BaseURL)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return fmt.Errorf("MediaMTX not reachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("MediaMTX returned status: %d", resp.StatusCode)
	}

	return nil
}
