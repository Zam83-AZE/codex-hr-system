# Makefile for Azman HR System

# Define variables
APP_NAME := azman-hr-system
BACKEND_DIR := backend
FRONTEND_DIR := frontend
DOCKER_COMPOSE := docker-compose.yml

# Default target
.PHONY: all
all: build

# Build backend
.PHONY: build-backend
build-backend:
	@echo "Building backend..."
	cd $(BACKEND_DIR) && go build -o $(APP_NAME)

# Build frontend
.PHONY: build-frontend
build-frontend:
	@echo "Building frontend..."
	cd $(FRONTEND_DIR) && npm install && npm run build

# Build both backend and frontend
.PHONY: build
build: build-backend build-frontend

# Run application using Docker Compose
.PHONY: up
up:
	@echo "Starting application with Docker Compose..."
	docker-compose -f $(DOCKER_COMPOSE) up --build

# Stop application
.PHONY: down
down:
	@echo "Stopping application..."
	docker-compose -f $(DOCKER_COMPOSE) down

# Run database migrations
.PHONY: migrate
migrate:
	@echo "Running database migrations..."
	cd $(BACKEND_DIR)/migrations && go run migrate.go

# Clean up build artifacts
.PHONY: clean
clean:
	@echo "Cleaning up..."
	rm -rf $(BACKEND_DIR)/$(APP_NAME)

# Help command
.PHONY: help
help:
	@echo "Makefile commands:"
	@echo "  make build          Build both backend and frontend"
	@echo "  make up             Start application with Docker Compose"
	@echo "  make down           Stop application"
	@echo "  make migrate        Run database migrations"
	@echo "  make clean          Clean up build artifacts"
	@echo "  make help           Show this help message"