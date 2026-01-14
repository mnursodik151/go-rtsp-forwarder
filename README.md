# RTSP Stream Forwarder

A lightweight Go service that forwards RTSP video streams to WebSocket (WSS) or HLS outputs using FFmpeg.

## Features

- 🎥 **RTSP Input**: Accept RTSP stream URLs from IP cameras or video sources
- 🌐 **WebSocket Output**: Real-time streaming via secure WebSocket (WSS)
- 📺 **HLS Output**: HTTP Live Streaming with adaptive bitrate support
- 🚀 **REST API**: Simple API for stream management
- ⚡ **Lightweight**: Minimal dependencies, efficient resource usage
- 🐳 **Docker Support**: Easy deployment with Docker and docker-compose
- 🔒 **Secure**: WSS support with SSL/TLS certificates
- 📊 **Concurrent Streams**: Handle up to 100 concurrent streams (configurable)

## Architecture

```
┌─────────────┐     REST API      ┌──────────────────┐
│   Client    │ ─────────────────> │  Go REST Server  │
└─────────────┘                    └──────────────────┘
                                           │
                                           │ Manages
                                           ▼
┌─────────────┐   RTSP Stream     ┌──────────────────┐
│  IP Camera  │ ─────────────────> │ Stream Manager   │
└─────────────┘                    └──────────────────┘
                                           │
                               ┌───────────┴───────────┐
                               │                       │
                          FFmpeg (Transcode)      FFmpeg (Segment)
                               │                       │
                               ▼                       ▼
┌─────────────┐   WSS:8443    ┌──────────────────┐   ┌──────────────┐
│  Browser    │ <──────────── │ WebSocket Server │   │  HLS Server  │
└─────────────┘               └──────────────────┘   └──────────────┘
                                                            │
┌─────────────┐   HTTP:8081                               │
│ Video Player│ <─────────────────────────────────────────┘
└─────────────┘
```

## Prerequisites

- **Go 1.21+** (for building from source)
- **FFmpeg** (must be installed and in PATH)
- **OpenSSL** (for generating SSL certificates)

### Install FFmpeg

**Windows:**
```powershell
# Using Chocolatey
choco install ffmpeg

# Or download from https://ffmpeg.org/download.html
```

**Linux:**
```bash
sudo apt-get update
sudo apt-get install ffmpeg
```

**macOS:**
```bash
brew install ffmpeg
```

## Quick Start

### 1. Clone and Setup

```bash
git clone https://github.com/yourusername/go-rtsp-forwarder.git
cd go-rtsp-forwarder

# Copy environment file
cp .env.example .env
```

### 2. Generate SSL Certificates (for WSS)

**Windows:**
```powershell
.\generate-cert.ps1
```

**Linux/macOS:**
```bash
chmod +x generate-cert.sh
./generate-cert.sh
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run the Service

```bash
go run cmd/server/main.go
```

The service will start on:
- **REST API**: http://localhost:8080
- **WebSocket (WSS)**: wss://localhost:8443
- **HLS**: http://localhost:8081

## Docker Deployment

### Using Docker Compose (Recommended)

```bash
# Build and start
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

### Using Docker

```bash
# Build image
docker build -t rtsp-forwarder .

# Run container
docker run -d \
  -p 8080:8080 \
  -p 8443:8443 \
  -p 8081:8081 \
  -v $(pwd)/web/hls:/app/web/hls \
  -v $(pwd)/certs:/app/certs \
  rtsp-forwarder
```

## API Documentation

### Base URL
```
http://localhost:8080/api
```

### Endpoints

#### 1. Start WebSocket Stream

**POST** `/api/streams/websocket`

Start a new RTSP stream forwarding to WebSocket (WSS).

**Request Body:**
```json
{
  "stream_id": "camera1",
  "rtsp_url": "rtsp://username:password@192.168.1.100:554/stream"
}
```

**Response:**
```json
{
  "success": true,
  "message": "WebSocket stream started successfully",
  "data": {
    "stream_id": "camera1",
    "type": "websocket",
    "status": "running",
    "wss_url": "wss://localhost:8443/stream/camera1"
  }
}
```

#### 2. Start HLS Stream

**POST** `/api/streams/hls`

Start a new RTSP stream forwarding to HLS.

**Request Body:**
```json
{
  "stream_id": "camera2",
  "rtsp_url": "rtsp://username:password@192.168.1.100:554/stream"
}
```

**Response:**
```json
{
  "success": true,
  "message": "HLS stream started successfully",
  "data": {
    "stream_id": "camera2",
    "type": "hls",
    "status": "running",
    "playlist_url": "http://localhost:8081/hls/camera2/playlist.m3u8"
  }
}
```

#### 3. List All Streams

**GET** `/api/streams`

**Response:**
```json
{
  "success": true,
  "message": "Streams retrieved successfully",
  "data": {
    "streams": [
      {
        "stream_id": "camera1",
        "rtsp_url": "rtsp://192.168.1.100:554/stream",
        "type": "websocket",
        "status": "running",
        "start_time": "2025-12-19T10:30:00Z"
      }
    ],
    "count": 1
  }
}
```

#### 4. Get Stream Info

**GET** `/api/streams/{stream_id}`

**Response:**
```json
{
  "success": true,
  "message": "Stream found",
  "data": {
    "stream_id": "camera1",
    "rtsp_url": "rtsp://192.168.1.100:554/stream",
    "type": "websocket",
    "status": "running",
    "start_time": "2025-12-19T10:30:00Z"
  }
}
```

#### 5. Stop Stream

**DELETE** `/api/streams/{stream_id}`

**Response:**
```json
{
  "success": true,
  "message": "Stream stopped successfully"
}
```

#### 6. Health Check

**GET** `/health`

**Response:**
```json
{
  "success": true,
  "message": "Service is healthy",
  "data": {
    "status": "ok"
  }
}
```

## Usage Examples

### Using cURL

#### Start HLS Stream
```bash
curl -X POST http://localhost:8080/api/streams/hls \
  -H "Content-Type: application/json" \
  -d '{
    "stream_id": "outdoor_cam",
    "rtsp_url": "rtsp://admin:password@192.168.1.100:554/live"
  }'
```

#### Start WebSocket Stream
```bash
curl -X POST http://localhost:8080/api/streams/websocket \
  -H "Content-Type: application/json" \
  -d '{
    "stream_id": "indoor_cam",
    "rtsp_url": "rtsp://admin:password@192.168.1.101:554/stream"
  }'
```

#### List Streams
```bash
curl http://localhost:8080/api/streams
```

#### Stop Stream
```bash
curl -X DELETE http://localhost:8080/api/streams/outdoor_cam
```

### Client Integration

#### WebSocket Client (JavaScript)
```javascript
const ws = new WebSocket('wss://localhost:8443/stream/camera1');

ws.onopen = () => {
  console.log('Connected to stream');
};

ws.onmessage = (event) => {
  // Handle video data (FLV format)
  const videoData = event.data;
  // Use a library like flv.js to decode and play
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};
```

#### HLS Player (HTML5)
```html
<!DOCTYPE html>
<html>
<head>
  <script src="https://cdn.jsdelivr.net/npm/hls.js@latest"></script>
</head>
<body>
  <video id="video" controls></video>
  <script>
    const video = document.getElementById('video');
    const videoSrc = 'http://localhost:8081/hls/camera2/playlist.m3u8';
    
    if (Hls.isSupported()) {
      const hls = new Hls();
      hls.loadSource(videoSrc);
      hls.attachMedia(video);
    } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
      video.src = videoSrc;
    }
  </script>
</body>
</html>
```

## Configuration

Configuration is managed through environment variables. See [.env.example](.env.example) for all options.

### Basic Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8080 | REST API server port |
| `WS_PORT` | 8443 | WebSocket (WSS) server port |
| `WS_CERT_FILE` | ./certs/server.crt | SSL certificate file |
| `WS_KEY_FILE` | ./certs/server.key | SSL private key file |
| `HLS_PORT` | 8081 | HLS server port |
| `HLS_OUTPUT_DIR` | ./web/hls | HLS output directory |
| `HLS_SEGMENT_TIME` | 2 | HLS segment duration (seconds) |
| `HLS_PLAYLIST_SIZE` | 5 | Number of segments in playlist |
| `MAX_CONCURRENT_STREAMS` | 100 | Maximum concurrent streams |
| `FFMPEG_PATH` | ffmpeg | Path to FFmpeg binary |

### RTSP Connection Configuration

Fine-tune RTSP connection behavior for different network conditions and camera types:

| Variable | Default | Description |
|----------|---------|-------------|
| `RTSP_TIMEOUT` | 10 | RTSP connection and I/O timeout (seconds) |
| `RTSP_TRANSPORT` | tcp | Transport protocol: `tcp`, `udp`, or `auto` |
| `RTSP_MAX_DELAY` | 5000000 | Max demuxer delay (microseconds) |

**Transport Protocol Guide**:
- `tcp` - Most reliable, works through firewalls (recommended)
- `udp` - Lower latency but may lose packets on poor networks
- `auto` - Tries TCP first, falls back to UDP if needed

### FFmpeg Tuning Configuration

Optimize FFmpeg for different streaming scenarios:

| Variable | Default | Description |
|----------|---------|-------------|
| `FFMPEG_ANALYZE_DURATION` | 2000000 | Stream analysis time (microseconds, 2s default) |
| `FFMPEG_PROBE_SIZE` | 1000000 | Probe size for format detection (bytes, 1MB) |
| `FFMPEG_BUFFER_SIZE` | 1024000 | Network buffer size (bytes, 1MB for UDP) |

**Tuning Tips**:
- **Slow cameras**: Increase `FFMPEG_ANALYZE_DURATION` to 5000000 (5s)
- **High bitrate streams**: Increase `FFMPEG_PROBE_SIZE` to 5000000 (5MB)
- **UDP streaming**: Increase `FFMPEG_BUFFER_SIZE` to 2048000 (2MB)

### Stream Recovery Configuration

Configure automatic retry and recovery behavior:

| Variable | Default | Description |
|----------|---------|-------------|
| `STREAM_RETRY_ENABLED` | true | Enable automatic stream retry on failure |
| `STREAM_RETRY_ATTEMPTS` | 3 | Maximum number of retry attempts |
| `STREAM_RETRY_INTERVAL` | 5 | Initial retry delay (seconds) |
| `STREAM_RETRY_BACKOFF` | true | Enable exponential backoff (5s, 10s, 20s...) |

**Recovery Behavior**:
- When `STREAM_RETRY_BACKOFF=true`: Delays increase exponentially (5s → 10s → 20s, capped at 60s)
- When `STREAM_RETRY_BACKOFF=false`: Uses fixed `STREAM_RETRY_INTERVAL` delay
- Stream marked as failed after exceeding `STREAM_RETRY_ATTEMPTS`

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers.go       # REST API handlers
│   │   └── router.go         # API routing
│   ├── config/
│   │   └── config.go         # Configuration management
│   └── stream/
│       ├── manager.go        # Stream lifecycle management
│       ├── websocket.go      # WebSocket server
│       └── hls.go           # HLS server
├── web/
│   └── hls/                 # HLS output directory
├── certs/                   # SSL certificates
├── .env.example             # Environment variables template
├── Dockerfile               # Docker image definition
├── docker-compose.yml       # Docker Compose configuration
├── generate-cert.sh         # SSL certificate generator (Linux/macOS)
├── generate-cert.ps1        # SSL certificate generator (Windows)
└── README.md               # This file
```

## Development

### Build Binary

```bash
go build -o rtsp-forwarder ./cmd/server
```

### Run Tests

```bash
go test ./...
```

### Format Code

```bash
go fmt ./...
```

## Troubleshooting

### WebSocket Server Won't Start

If you see "WebSocket server error (may need certificates)", generate SSL certificates:
```powershell
.\generate-cert.ps1  # Windows
./generate-cert.sh   # Linux/macOS
```

### FFmpeg Not Found

Ensure FFmpeg is installed and in your PATH:
```bash
ffmpeg -version
```

If not found, install FFmpeg or set the `FFMPEG_PATH` environment variable.

### Stream Won't Start or Hangs

#### VLC RTSP Server Compatibility Issues

If streaming from **VLC Player** to RTSP and ffmpeg hangs or times out:

**Problem**: VLC's built-in RTSP server has limited compatibility with standard RTSP clients.

**Solution**: Use the proper VLC streaming format with RTP/RTSP:

```bash
# Correct VLC command line format
vlc "your_video.mp4" --loop --sout="#transcode{vcodec=h264,vb=2000,acodec=mpga,ab=128}:rtp{sdp=rtsp://:8554/stream}"
```

**Key points**:
- Use `rtp{sdp=rtsp://...}` instead of just `rtsp://`
- This creates a proper RTSP server that ffmpeg can connect to
- Test with: `ffmpeg -i rtsp://localhost:8554/stream -t 5 -f null -`

#### Test RTSP Connection

1. **Verify RTSP URL is accessible**:
   ```bash
   # Quick test (5 seconds)
   ffmpeg -rtsp_transport tcp -i rtsp://your-rtsp-url -t 5 -f null -
   
   # With VLC player
   ffplay rtsp://your-rtsp-url
   ```

2. **Try different transport protocols**:
   ```bash
   # Try TCP (more reliable)
   RTSP_TRANSPORT=tcp
   
   # Try UDP (faster but may lose packets)
   RTSP_TRANSPORT=udp
   
   # Try auto fallback
   RTSP_TRANSPORT=auto
   ```

3. **Adjust timeout settings** in `.env`:
   ```env
   RTSP_TIMEOUT=15              # Connection and I/O timeout (seconds)
   FFMPEG_ANALYZE_DURATION=5000000  # 5 seconds (microseconds)
   ```

4. **Check FFmpeg logs** in console output for specific errors:
   - `Connection refused` → Check RTSP URL and network
   - `Connection timed out` → Increase `RTSP_TIMEOUT`
   - `Invalid data found` → Camera may not support TCP, try `RTSP_TRANSPORT=udp`
   - `Operation not permitted` → Check firewall rules

#### Stream Retry Configuration

The forwarder automatically retries failed streams. Configure in `.env`:

```env
STREAM_RETRY_ENABLED=true      # Enable automatic retry
STREAM_RETRY_ATTEMPTS=3        # Max retry attempts
STREAM_RETRY_INTERVAL=5        # Seconds between retries
STREAM_RETRY_BACKOFF=true      # Exponential backoff (5s, 10s, 20s...)
```

### Port Already in Use

Change ports in `.env` file:
```env
SERVER_PORT=8090
WS_PORT=8453
HLS_PORT=8091
```

## Performance Tips

- **Hardware Acceleration**: Configure FFmpeg with hardware encoding (e.g., `-c:v h264_nvenc` for NVIDIA GPUs)
- **Transcoding**: Disable transcoding if source format is compatible (use `-c copy`)
- **Segment Size**: Adjust `HLS_SEGMENT_TIME` based on latency requirements (lower = more latency, higher = less segments)
- **Concurrent Streams**: Adjust `MAX_CONCURRENT_STREAMS` based on server capacity

## Security Considerations

- **Authentication**: Currently open (no authentication). Add authentication middleware for production.
- **SSL/TLS**: Use valid SSL certificates for WSS in production (not self-signed).
- **Network**: Restrict access using firewall rules.
- **RTSP Credentials**: Store RTSP credentials securely (environment variables, secrets management).

## License

MIT License - see LICENSE file for details

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## Support

For issues and questions, please open an issue on GitHub.
