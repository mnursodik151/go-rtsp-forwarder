# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-12-19

### Added

#### Core Features
- RTSP stream forwarding to WebSocket (WSS) and HLS outputs
- REST API for stream management with gorilla/mux
- Stream lifecycle manager with FFmpeg integration
- Concurrent stream handling (up to 100 streams by default)
- Configuration via environment variables
- Health check endpoint

#### WebSocket Streaming
- Secure WebSocket (WSS) server with SSL/TLS support
- FLV format output for browser compatibility
- Multiple concurrent clients per stream
- Automatic client connection management
- Binary message streaming

#### HLS Streaming
- HTTP Live Streaming with M3U8 playlists
- Configurable segment duration (default 2 seconds)
- Configurable playlist size (default 5 segments)
- Automatic segment cleanup
- CORS-enabled for browser access

#### API Endpoints
- `POST /api/streams/websocket` - Start WebSocket stream
- `POST /api/streams/hls` - Start HLS stream
- `GET /api/streams` - List all active streams
- `GET /api/streams/{id}` - Get stream information
- `DELETE /api/streams/{id}` - Stop stream
- `GET /health` - Service health check

#### Docker Support
- Dockerfile with Alpine Linux base
- FFmpeg pre-installed in container
- Docker Compose configuration
- Volume mounts for HLS output and certificates
- Multi-stage build for smaller images

#### Development Tools
- PowerShell build script (build.ps1) for Windows
- Makefile for Linux/macOS
- SSL certificate generation scripts (PowerShell and Bash)
- Web-based test client (test-client.html)
- API test examples

#### Documentation
- Comprehensive README with examples
- Quick start guide (QUICKSTART.md)
- API testing documentation (API_TESTS.md)
- Implementation summary (IMPLEMENTATION.md)
- Environment variable configuration template

#### Project Structure
- Clean architecture with cmd/internal separation
- Configuration package for env management
- API package for HTTP handlers
- Stream package for streaming logic
- Proper Go module setup

### Technical Details

#### Dependencies
- `github.com/gorilla/mux` v1.8.1 - HTTP routing
- `github.com/gorilla/websocket` v1.5.3 - WebSocket implementation
- FFmpeg (external) - Video transcoding

#### Configuration Options
- Server ports (API, WebSocket, HLS)
- SSL certificate paths
- HLS segment and playlist settings
- Maximum concurrent streams
- FFmpeg binary path

#### Features by Design
- No authentication (open access as per requirements)
- No CGo dependencies (pure Go + CLI FFmpeg)
- Process-based stream isolation
- Automatic resource cleanup
- Graceful shutdown handling

### Security Considerations

- SSL/TLS support for WebSocket connections
- Self-signed certificate generation for development
- Note: Production deployments should use valid certificates
- Note: No authentication implemented by design

### Performance

- Lightweight design with minimal dependencies
- Efficient concurrent stream handling
- Process-based isolation per stream
- Configurable resource limits

### Known Limitations

- No built-in authentication (by design)
- Self-signed certificates for development only
- Basic error handling and logging
- No stream state persistence
- No built-in metrics/monitoring

---

## Future Considerations (Not Implemented)

These features were considered but not implemented in v1.0.0:

- Authentication and authorization
- Prometheus metrics
- Stream recording to disk
- Multiple quality transcoding
- RTMP input support
- WebRTC output support
- Admin dashboard UI
- Database for stream persistence
- Advanced health checks

---

## Version History

- **1.0.0** (2025-12-19) - Initial release with full feature set

---

For migration guides and upgrade instructions, see README.md.
