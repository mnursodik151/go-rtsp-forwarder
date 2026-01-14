.PHONY: help build run test clean docker-build docker-up docker-down cert deps

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

deps: ## Install Go dependencies
	go mod download
	go mod tidy

cert: ## Generate SSL certificates for WSS
	@bash generate-cert.sh

build: ## Build the application
	go build -o bin/rtsp-forwarder ./cmd/server

run: ## Run the application
	go run cmd/server/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts and HLS files
	rm -rf bin/
	rm -rf web/hls/*
	find . -name "*.test" -delete
	find . -name "*.out" -delete

docker-build: ## Build Docker image
	docker-compose build

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

fmt: ## Format Go code
	go fmt ./...

lint: ## Run Go linter
	golangci-lint run

dev: cert deps ## Setup development environment
	@echo "Development environment ready!"
	@echo "Run 'make run' to start the service"
