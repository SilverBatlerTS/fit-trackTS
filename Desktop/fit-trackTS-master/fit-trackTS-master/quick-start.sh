#!/bin/bash
# FitTrack Quick Start Script
# Supports: Linux, macOS, Windows (Git Bash / WSL)

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}╔════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║      FitTrack - Quick Start Script          ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════╝${NC}"
echo ""

# Check prerequisites
check_prerequisites() {
    echo -e "${YELLOW}Checking prerequisites...${NC}"
    
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go is not installed. Please install Go 1.22+${NC}"
        exit 1
    else
        echo -e "${GREEN}✅ Go $(go version | awk '{print $3}')${NC}"
    fi
    
    if ! command -v node &> /dev/null; then
        echo -e "${RED}❌ Node.js is not installed. Please install Node.js 18+${NC}"
        exit 1
    else
        echo -e "${GREEN}✅ Node.js $(node --version)${NC}"
    fi
    
    if ! command -v npm &> /dev/null; then
        echo -e "${RED}❌ npm is not installed${NC}"
        exit 1
    else
        echo -e "${GREEN}✅ npm $(npm --version)${NC}"
    fi
    
    echo ""
}

# Start frontend
start_frontend() {
    echo -e "${BLUE}Starting Frontend...${NC}"
    cd frontend
    
    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}Installing npm dependencies...${NC}"
        npm install
    fi
    
    echo -e "${GREEN}Frontend starting on http://localhost:5173${NC}"
    npm run dev &
    FRONTEND_PID=$!
    sleep 2
}

# Start backend
start_backend() {
    echo -e "${BLUE}Starting Backend...${NC}"
    cd backend
    
    echo -e "${YELLOW}Downloading dependencies...${NC}"
    go mod download
    
    echo -e "${GREEN}Backend starting on http://localhost:8080${NC}"
    echo -e "${YELLOW}Note: Database connection will be required for full functionality${NC}"
    go run ./cmd/api &
    BACKEND_PID=$!
    sleep 2
}

# Setup Docker (optional)
setup_docker() {
    read -p "Do you want to start PostgreSQL + Redis with Docker? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if ! command -v docker &> /dev/null; then
            echo -e "${RED}❌ Docker is not installed${NC}"
            return
        fi
        
        echo -e "${YELLOW}Starting Docker services...${NC}"
        docker-compose up -d postgres redis
        echo -e "${GREEN}✅ PostgreSQL and Redis started${NC}"
        sleep 3
    fi
}

# Main execution
main() {
    check_prerequisites
    
    echo -e "${YELLOW}Select startup mode:${NC}"
    echo "1. Frontend only (recommended for development without Docker)"
    echo "2. Full stack (requires Docker)"
    echo "3. Both (frontend + backend, will try to connect to DB)"
    read -p "Enter choice (1-3): " choice
    
    case $choice in
        1)
            start_frontend
            ;;
        2)
            setup_docker
            start_backend
            ;;
        3)
            setup_docker
            cd ..
            start_backend
            cd ..
            start_frontend
            ;;
        *)
            echo -e "${RED}Invalid choice${NC}"
            exit 1
            ;;
    esac
    
    echo ""
    echo -e "${GREEN}╔════════════════════════════════════════════╗${NC}"
    echo -e "${GREEN}║     FitTrack is running!                   ║${NC}"
    echo -e "${GREEN}╚════════════════════════════════════════════╝${NC}"
    echo ""
    echo -e "${BLUE}Frontend:${NC} http://localhost:5173"
    echo -e "${BLUE}Backend:${NC}  http://localhost:8080"
    echo ""
    echo -e "${YELLOW}Documentation:${NC}"
    echo "  Setup & Development: DEVELOPMENT.md"
    echo "  Test Report:         TEST_REPORT.md"
    echo "  Phase Completion:    PHASE_COMPLETION_2D.md"
    echo ""
    echo -e "${YELLOW}Press Ctrl+C to stop${NC}"
    
    # Wait for background processes
    wait
}

main
