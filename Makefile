.PHONY: all build run test clean seed help

# Default target
all: help

# Help
help:
	@echo "Shopping Cart Application - Make Commands"
	@echo ""
	@echo "Usage:"
	@echo "  make build          Build the backend application"
	@echo "  make run            Run the backend locally"
	@echo "  make test           Run backend tests"
	@echo "  make seed           Seed the database with sample data"
	@echo "  make frontend       Start frontend development server"
	@echo "  make frontend-build Build frontend for production"
	@echo "  make clean          Clean build artifacts"
	@echo "  make dev            Run both backend and frontend for development"
	@echo "  make init           Install all dependencies"
	@echo "  make setup          Full setup (init + seed)"

# Backend commands
build:
	cd backend && go build -o bin/server ./cmd/server

run:
	cd backend && go run ./cmd/server

test:
	cd backend && go test -v ./...

test-coverage:
	cd backend && go test -v -coverprofile=coverage.out ./...
	cd backend && go tool cover -html=coverage.out -o coverage.html

seed:
	cd backend && go run ./scripts/seed.go

# Frontend commands
frontend:
	cd frontend && npm run dev

frontend-install:
	cd frontend && npm install

frontend-build:
	cd frontend && npm run build

# Development
dev:
	@echo "Starting backend and frontend..."
	@make run &
	@make frontend

# Clean
clean:
	rm -rf backend/bin
	rm -rf backend/shopping_cart.db
	rm -rf frontend/dist
	rm -rf frontend/node_modules

# Initialize
init:
	@echo "Initializing project..."
	cd backend && go mod download
	cd frontend && npm install
	@echo "Project initialized successfully!"

# Full setup
setup: init seed
	@echo "Setup complete! Run 'make dev' to start development servers."
