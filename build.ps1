# PowerShell build script for RTSP Stream Forwarder

param(
    [Parameter(Position=0)]
    [string]$Command = "help"
)

function Show-Help {
    Write-Host "RTSP Stream Forwarder - Build Script" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Available commands:" -ForegroundColor Yellow
    Write-Host "  help          - Show this help message"
    Write-Host "  deps          - Install Go dependencies"
    Write-Host "  cert          - Generate SSL certificates"
    Write-Host "  build         - Build the application"
    Write-Host "  run           - Run the application"
    Write-Host "  test          - Run tests"
    Write-Host "  clean         - Clean build artifacts"
    Write-Host "  docker-build  - Build Docker image"
    Write-Host "  docker-up     - Start Docker containers"
    Write-Host "  docker-down   - Stop Docker containers"
    Write-Host "  dev           - Setup development environment"
    Write-Host ""
    Write-Host "Usage: .\build.ps1 <command>" -ForegroundColor Green
}

function Install-Dependencies {
    Write-Host "Installing Go dependencies..." -ForegroundColor Cyan
    go mod download
    go mod tidy
    Write-Host "Dependencies installed!" -ForegroundColor Green
}

function Generate-Certificate {
    Write-Host "Generating SSL certificates..." -ForegroundColor Cyan
    & .\generate-cert.ps1
}

function Build-Application {
    Write-Host "Building application..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path bin | Out-Null
    go build -o bin\rtsp-forwarder.exe .\cmd\server
    Write-Host "Build complete! Binary: bin\rtsp-forwarder.exe" -ForegroundColor Green
}

function Run-Application {
    Write-Host "Starting RTSP Stream Forwarder..." -ForegroundColor Cyan
    go run .\cmd\server\main.go
}

function Run-Tests {
    Write-Host "Running tests..." -ForegroundColor Cyan
    go test -v ./...
}

function Clean-Artifacts {
    Write-Host "Cleaning build artifacts..." -ForegroundColor Cyan
    Remove-Item -Recurse -Force bin -ErrorAction SilentlyContinue
    Remove-Item -Recurse -Force web\hls\* -ErrorAction SilentlyContinue
    Get-ChildItem -Recurse -Filter "*.test" | Remove-Item -Force
    Get-ChildItem -Recurse -Filter "*.out" | Remove-Item -Force
    Write-Host "Clean complete!" -ForegroundColor Green
}

function Docker-Build {
    Write-Host "Building Docker image..." -ForegroundColor Cyan
    docker-compose build
}

function Docker-Up {
    Write-Host "Starting Docker containers..." -ForegroundColor Cyan
    docker-compose up -d
    Write-Host "Containers started!" -ForegroundColor Green
    Write-Host "View logs: docker-compose logs -f" -ForegroundColor Yellow
}

function Docker-Down {
    Write-Host "Stopping Docker containers..." -ForegroundColor Cyan
    docker-compose down
    Write-Host "Containers stopped!" -ForegroundColor Green
}

function Setup-Dev {
    Write-Host "Setting up development environment..." -ForegroundColor Cyan
    Generate-Certificate
    Install-Dependencies
    Write-Host ""
    Write-Host "Development environment ready!" -ForegroundColor Green
    Write-Host "Run '.\build.ps1 run' to start the service" -ForegroundColor Yellow
}

# Execute command
switch ($Command.ToLower()) {
    "help" { Show-Help }
    "deps" { Install-Dependencies }
    "cert" { Generate-Certificate }
    "build" { Build-Application }
    "run" { Run-Application }
    "test" { Run-Tests }
    "clean" { Clean-Artifacts }
    "docker-build" { Docker-Build }
    "docker-up" { Docker-Up }
    "docker-down" { Docker-Down }
    "dev" { Setup-Dev }
    default {
        Write-Host "Unknown command: $Command" -ForegroundColor Red
        Write-Host ""
        Show-Help
        exit 1
    }
}
