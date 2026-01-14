FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o rtsp-forwarder ./cmd/server

# Final stage
FROM alpine:latest

# Install CA certificates only (FFmpeg no longer needed)
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/rtsp-forwarder .

# Create directories
RUN mkdir -p /app/certs

# Expose ports
EXPOSE 8080 8081

# Run the application
CMD ["./rtsp-forwarder"]
