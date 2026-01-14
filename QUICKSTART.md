# Quick Start Guide

Get up and running with RTSP Stream Forwarder in 5 minutes!

## 1. Prerequisites Check

Ensure you have these installed:
```bash
# Check Go
go version  # Should be 1.21+

# Check FFmpeg
ffmpeg -version

# Check OpenSSL (for certificates)
openssl version
```

## 2. Setup (Windows)

```powershell
# Navigate to project
cd d:\Projects\go-rtsp-forwarder

# Setup development environment (installs deps + generates certs)
.\build.ps1 dev

# Run the service
.\build.ps1 run
```

## 2. Setup (Linux/macOS)

```bash
# Navigate to project
cd /path/to/go-rtsp-forwarder

# Setup development environment
make dev

# Run the service
make run
```

## 3. Test the Service

### Option A: Use the Web Interface

Open [test-client.html](test-client.html) in your browser:
```bash
# Windows
start test-client.html

# macOS
open test-client.html

# Linux
xdg-open test-client.html
```

### Option B: Use cURL

**Start an HLS stream:**
```bash
curl -X POST http://localhost:8080/api/streams/hls \
  -H "Content-Type: application/json" \
  -d '{
    "stream_id": "camera1",
    "rtsp_url": "rtsp://your-camera-ip:554/stream"
  }'
```

**View the HLS stream:**
```
http://localhost:8081/hls/camera1/playlist.m3u8
```

Open this URL in VLC, a video player, or browser with HLS support.

## 4. Common RTSP URL Formats

Replace with your actual camera details:

**Generic IP Camera:**
```
rtsp://username:password@192.168.1.100:554/stream
```

**Hikvision:**
```
rtsp://admin:password@192.168.1.100:554/Streaming/Channels/101
```

**Dahua:**
```
rtsp://admin:password@192.168.1.100:554/cam/realmonitor?channel=1&subtype=0
```

**Axis:**
```
rtsp://username:password@192.168.1.100:554/axis-media/media.amp
```

**Amcrest:**
```
rtsp://admin:password@192.168.1.100:554/cam/realmonitor?channel=1&subtype=1
```

**Reolink:**
```
rtsp://admin:password@192.168.1.100:554/h264Preview_01_main
```

## 5. Quick Commands Reference

### Windows (PowerShell)
```powershell
# Build
.\build.ps1 build

# Run
.\build.ps1 run

# Clean
.\build.ps1 clean

# Docker
.\build.ps1 docker-up
.\build.ps1 docker-down
```

### Linux/macOS (Make)
```bash
# Build
make build

# Run
make run

# Clean
make clean

# Docker
make docker-up
make docker-down
```

## 6. Access Points

Once running, you have access to:

| Service | URL | Description |
|---------|-----|-------------|
| REST API | http://localhost:8080 | Stream management |
| WebSocket | wss://localhost:8443 | WSS streaming |
| HLS | http://localhost:8081 | HLS streaming |
| Health | http://localhost:8080/health | Service health |

## 7. Troubleshooting

**Service won't start?**
- Check if ports 8080, 8081, 8443 are available
- Verify FFmpeg is installed: `ffmpeg -version`
- Check logs for specific errors

**WebSocket error?**
- Generate certificates: `.\generate-cert.ps1` (Windows) or `./generate-cert.sh` (Linux/macOS)
- Accept self-signed certificate in browser

**Stream won't start?**
- Verify RTSP URL is correct and accessible
- Test RTSP URL with: `ffplay rtsp://your-url`
- Check camera credentials and network connectivity

**FFmpeg not found?**
- Install FFmpeg and add to PATH
- Or set `FFMPEG_PATH` in `.env` file

## 8. Next Steps

- Read [README.md](README.md) for detailed documentation
- Check [API_TESTS.md](API_TESTS.md) for API examples
- Explore configuration options in [.env.example](.env.example)
- Deploy with Docker: `docker-compose up -d`

## 9. Example: Complete Workflow

```bash
# 1. Start HLS stream
curl -X POST http://localhost:8080/api/streams/hls \
  -H "Content-Type: application/json" \
  -d '{"stream_id": "cam1", "rtsp_url": "rtsp://admin:admin@192.168.1.100:554/stream"}'

# 2. List active streams
curl http://localhost:8080/api/streams

# 3. Watch stream in VLC
vlc http://localhost:8081/hls/cam1/playlist.m3u8

# 4. Stop stream
curl -X DELETE http://localhost:8080/api/streams/cam1
```

## 10. Production Deployment

For production use:

1. **Use real SSL certificates** (not self-signed)
2. **Add authentication** to REST API
3. **Configure firewall** rules
4. **Use reverse proxy** (nginx/Traefik)
5. **Set resource limits** in config
6. **Monitor with logging** and metrics
7. **Use Docker** for easier deployment

See [README.md](README.md) for production deployment details.

---

**Need Help?** Open an issue on GitHub or check the documentation!
