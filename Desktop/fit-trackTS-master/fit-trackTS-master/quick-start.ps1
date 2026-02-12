# FitTrack Quick Start Script (Windows PowerShell)
# Usage: .\quick-start.ps1

Write-Host "`n╔════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║      FitTrack - Quick Start Script          ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════╝`n" -ForegroundColor Cyan

# Check prerequisites
Write-Host "Checking prerequisites..." -ForegroundColor Yellow

$missingTools = @()

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $missingTools += "Go"
} else {
    $goVersion = go version | Select-String -Pattern "go version" -ErrorAction SilentlyContinue
    Write-Host "✅ Go $goVersion" -ForegroundColor Green
}

if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
    $missingTools += "Node.js"
} else {
    $nodeVersion = node --version
    Write-Host "✅ Node.js $nodeVersion" -ForegroundColor Green
}

if (-not (Get-Command npm -ErrorAction SilentlyContinue)) {
    $missingTools += "npm"
} else {
    $npmVersion = npm --version
    Write-Host "✅ npm $npmVersion" -ForegroundColor Green
}

if ($missingTools.Count -gt 0) {
    Write-Host "❌ Missing tools: $($missingTools -join ', ')" -ForegroundColor Red
    Write-Host "Please install the missing dependencies and try again." -ForegroundColor Red
    exit 1
}

Write-Host ""

# Ask for startup mode
Write-Host "Select startup mode:" -ForegroundColor Yellow
Write-Host "1. Frontend only (recommended for development without Docker)"
Write-Host "2. Full stack (requires Docker)"
Write-Host "3. Both (frontend + backend, will try to connect to DB)"
$choice = Read-Host "Enter choice (1-3)"

switch ($choice) {
    "1" {
        # Frontend only
        Write-Host "Starting Frontend..." -ForegroundColor Cyan
        Set-Location frontend
        
        if (-not (Test-Path node_modules)) {
            Write-Host "Installing npm dependencies..." -ForegroundColor Yellow
            npm install
        }
        
        Write-Host "Frontend starting on http://localhost:5173" -ForegroundColor Green
        Write-Host "You can open it in your browser now." -ForegroundColor Green
        npm run dev
    }
    
    "2" {
        # Full stack with Docker
        Write-Host "Starting Docker services..." -ForegroundColor Cyan
        
        if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
            Write-Host "❌ Docker is not installed or not in PATH" -ForegroundColor Red
            Write-Host "Please install Docker Desktop and try again." -ForegroundColor Red
            exit 1
        }
        
        docker-compose up -d postgres redis
        Write-Host "✅ PostgreSQL and Redis started" -ForegroundColor Green
        
        Start-Sleep -Seconds 3
        
        Write-Host "Starting Backend..." -ForegroundColor Cyan
        Set-Location backend
        
        Write-Host "Downloading Go dependencies..." -ForegroundColor Yellow
        go mod download
        
        Write-Host "Backend starting on http://localhost:8080" -ForegroundColor Green
        go run ./cmd/api
    }
    
    "3" {
        # Both
        Write-Host "Starting Docker services..." -ForegroundColor Cyan
        
        if (Get-Command docker -ErrorAction SilentlyContinue) {
            docker-compose up -d postgres redis
            Write-Host "✅ PostgreSQL and Redis started" -ForegroundColor Green
            Start-Sleep -Seconds 3
        }
        
        # Start backend in new window
        Write-Host "Starting Backend in new window..." -ForegroundColor Cyan
        Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd backend; go run ./cmd/api"
        Start-Sleep -Seconds 2
        
        # Start frontend in current window
        Write-Host "Starting Frontend..." -ForegroundColor Cyan
        Set-Location frontend
        
        if (-not (Test-Path node_modules)) {
            Write-Host "Installing npm dependencies..." -ForegroundColor Yellow
            npm install
        }
        
        Write-Host "Frontend starting on http://localhost:5173" -ForegroundColor Green
        npm run dev
    }
    
    default {
        Write-Host "Invalid choice" -ForegroundColor Red
        exit 1
    }
}

Write-Host "`n╔════════════════════════════════════════════╗" -ForegroundColor Green
Write-Host "║     FitTrack is running!                   ║" -ForegroundColor Green
Write-Host "╚════════════════════════════════════════════╝`n" -ForegroundColor Green

Write-Host "Frontend: http://localhost:5173" -ForegroundColor Cyan
Write-Host "Backend:  http://localhost:8080" -ForegroundColor Cyan
Write-Host ""
Write-Host "Documentation:" -ForegroundColor Yellow
Write-Host "  Setup & Development: DEVELOPMENT.md"
Write-Host "  Test Report:         TEST_REPORT.md"
Write-Host "  Phase Completion:    PHASE_COMPLETION_2D.md"
Write-Host ""
Write-Host "Press Ctrl+C to stop" -ForegroundColor Yellow
