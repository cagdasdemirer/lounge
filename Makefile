# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Protobuf parameters
PROTOC=protoc
PROTO_DIR=proto
PROTO_FILES=$(shell find $(PROTO_DIR) -name "*.proto")

.PHONY: all build clean deps run run-sentiment run-producer run-consumer run-rest-api stop docker-build docker-up docker-down docker-logs docker-clean unit-test unit-test-coverage unit-test-verbose unit-test-race unit-test-short test-models test-repository test-cache test-env test-kafka test-services

all: build

# Build all applications
build:
	$(GOBUILD) -o bin/producer ./cmd/producer
	$(GOBUILD) -o bin/consumer ./cmd/consumer
	$(GOBUILD) -o bin/sentiment ./cmd/sentiment
	$(GOBUILD) -o bin/rest-api ./cmd/rest-api

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf bin/

# Unit Tests
unit-test:
	@echo "Running all unit tests..."
	@$(GOTEST) ./internal/... -v
	@echo "Unit tests completed!"

unit-test-coverage:
	@echo "Running unit tests with coverage..."
	@$(GOTEST) ./internal/... -v -coverprofile=coverage.out
	@echo "Coverage report generated: coverage.out"
	@echo "To view coverage: go tool cover -html=coverage.out"

unit-test-verbose:
	@echo "Running unit tests with verbose output..."
	@$(GOTEST) ./internal/... -v -count=1

unit-test-race:
	@echo "Running unit tests with race detection..."
	@$(GOTEST) ./internal/... -v -race

unit-test-short:
	@echo "Running unit tests (short mode)..."
	@$(GOTEST) ./internal/... -v -short

# Test specific packages
test-models:
	@echo "Running models tests..."
	@$(GOTEST) ./internal/models/... -v

test-repository:
	@echo "Running repository tests..."
	@$(GOTEST) ./internal/db/repository/... -v

test-cache:
	@echo "Running cache tests..."
	@$(GOTEST) ./internal/cache/... -v

test-env:
	@echo "Running environment tests..."
	@$(GOTEST) ./internal/env_test.go ./internal/env.go -v

test-kafka:
	@echo "Running kafka tests..."
	@$(GOTEST) ./internal/kafka/... -v

test-services:
	@echo "Running services tests..."
	@$(GOTEST) ./internal/services/... -v

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Note: Proto files and Swagger docs are committed to the repository
# No need to generate them locally

# Run all services in background
run:
	@echo "Building and starting all services..."
	@echo "Starting sentiment service..."
	@$(GOBUILD) -o bin/sentiment ./cmd/sentiment && ./bin/sentiment &
	@sleep 2
	@echo "Starting producer..."
	@$(GOBUILD) -o bin/producer ./cmd/producer && ./bin/producer &
	@sleep 2
	@echo "Starting consumer..."
	@$(GOBUILD) -o bin/consumer ./cmd/consumer && ./bin/consumer &
	@sleep 2
	@echo "Starting REST API..."
	@$(GOBUILD) -o bin/rest-api ./cmd/rest-api && ./bin/rest-api &
	@echo "All services started! Press Ctrl+C to stop all services."
	@echo "Services running:"
	@echo "  - Sentiment gRPC: localhost:50051"
	@echo "  - Producer: Publishing to 'comments' topic"
	@echo "  - Consumer: Processing from 'comments' topic"
	@echo "  - REST API: localhost:8080"
	@trap 'killall sentiment producer consumer rest-api 2>/dev/null; exit' INT TERM; wait

# Run individual services
run-sentiment:
	@echo "Starting sentiment service..."
	@$(GOBUILD) -o bin/sentiment ./cmd/sentiment && ./bin/sentiment

run-producer:
	@echo "Starting producer..."
	@$(GOBUILD) -o bin/producer ./cmd/producer && ./bin/producer

run-consumer:
	@echo "Starting consumer..."
	@$(GOBUILD) -o bin/consumer ./cmd/consumer && ./bin/consumer

run-rest-api:
	@echo "Starting REST API..."
	@$(GOBUILD) -o bin/rest-api ./cmd/rest-api && ./bin/rest-api

# Stop all services gracefully
stop:
	@echo "Stopping all services gracefully..."
	@echo "Sending SIGTERM to all services..."
	@killall -TERM sentiment producer consumer rest-api 2>/dev/null || true
	@echo "Waiting for graceful shutdown (10 seconds)..."
	@sleep 10
	@echo "Checking for remaining processes..."
	@if pgrep -f "sentiment|producer|consumer|rest-api" > /dev/null; then \
		echo "Some services still running, sending SIGKILL..."; \
		killall -KILL sentiment producer consumer rest-api 2>/dev/null || true; \
		sleep 2; \
	fi
	@echo "All services stopped."

# Force stop all services (immediate shutdown)
force-stop:
	@echo "Force stopping all services..."
	@killall -KILL sentiment producer consumer rest-api 2>/dev/null || true
	@echo "All services force stopped."

# Development setup
setup: deps build
	@echo "Setup complete! All dependencies installed."
	@echo "Next steps:"
	@echo "  1. Start MongoDB and Kafka"
	@echo "  2. Run 'make run' to start all services"
	@echo "  3. Visit http://localhost:8080/swagger for API docs"

# Quick start - run everything
start: build run

# Run with custom configuration
run-custom:
	@echo "Starting services with custom configuration..."
	@echo "Starting sentiment service..."
	@$(GOBUILD) -o bin/sentiment ./cmd/sentiment && ./bin/sentiment -port=50051 &
	@sleep 2
	@echo "Starting producer with custom settings..."
	@$(GOBUILD) -o bin/producer ./cmd/producer && ./bin/producer -minWords=5 -maxWords=15 -minMs=500 -maxMs=2000 -stopAfter=100 &
	@sleep 2
	@echo "Starting consumer..."
	@$(GOBUILD) -o bin/consumer ./cmd/consumer && ./bin/consumer -broker=localhost:9092 -grpc-endpoint=localhost:50051 &
	@sleep 2
	@echo "Starting REST API..."
	@$(GOBUILD) -o bin/rest-api ./cmd/rest-api && ./bin/rest-api -port=8080 &
	@echo "All services started with custom configuration!"
	@echo "Services running:"
	@echo "  - Sentiment gRPC: localhost:50051"
	@echo "  - Producer: Publishing to 'comments' topic (100 comments, 0.5-2s intervals)"
	@echo "  - Consumer: Processing from 'comments' topic"
	@echo "  - REST API: localhost:8080"
	@trap 'killall sentiment producer consumer rest-api 2>/dev/null; exit' INT TERM; wait

# Run producer with specific comment count
run-producer-limited:
	@echo "Starting producer with limited comments..."
	@$(GOBUILD) -o bin/producer ./cmd/producer && ./bin/producer -stopAfter=50 -minMs=200 -maxMs=800

# Run consumer in debug mode
run-consumer-debug:
	@echo "Starting consumer in debug mode..."
	@GIN_MODE=debug $(GOBUILD) -o bin/consumer ./cmd/consumer && ./bin/consumer

# Run REST API in debug mode
run-rest-api-debug:
	@echo "Starting REST API in debug mode..."
	@GIN_MODE=debug $(GOBUILD) -o bin/rest-api ./cmd/rest-api && ./bin/rest-api

# Note: Test commands will be added when needed

# Check service status
status:
	@echo "Checking service status..."
	@echo "MongoDB:"
	@pgrep -f mongod > /dev/null && echo "  ✓ MongoDB is running" || echo "  ✗ MongoDB is not running"
	@echo "Kafka:"
	@pgrep -f kafka > /dev/null && echo "  ✓ Kafka is running" || echo "  ✗ Kafka is not running"
	@echo "Services:"
	@pgrep -f sentiment > /dev/null && echo "  ✓ Sentiment service is running" || echo "  ✗ Sentiment service is not running"
	@pgrep -f producer > /dev/null && echo "  ✓ Producer is running" || echo "  ✗ Producer is not running"
	@pgrep -f consumer > /dev/null && echo "  ✓ Consumer is running" || echo "  ✗ Consumer is not running"
	@pgrep -f rest-api > /dev/null && echo "  ✓ REST API is running" || echo "  ✗ REST API is not running"

# Clean everything including logs and temp files
clean-all: clean
	@echo "Cleaning all generated files..."
	@rm -rf logs/
	@rm -rf tmp/
	@rm -rf .env.local
	@echo "All files cleaned."

# Show API documentation info
docs:
	@echo "API documentation is available at: http://localhost:8080/swagger/index.html"
	@echo "Swagger files are committed in the api/ directory"

# Docker Commands
docker-build:
	@echo "Building Docker images for all services..."
	cd docker && docker-compose build

docker-up:
	@echo "Starting all services with Docker Compose..."
	cd docker && docker-compose up -d
	@echo "All services started! Check status with 'make docker-status'"
	@echo "Services available:"
	@echo "  - REST API: http://localhost:8080"
	@echo "  - Swagger UI: http://localhost:8080/swagger/index.html"
	@echo "  - MongoDB: localhost:27017"
	@echo "  - Redis: localhost:6379"
	@echo "  - Kafka: localhost:9092"
	@echo "  - Grafana: http://localhost:3000 (admin/admin)"
	@echo "  - Prometheus: http://localhost:9090"
	@echo "  - Loki: http://localhost:3100"

docker-down:
	@echo "Stopping all Docker services..."
	cd docker && docker-compose down
	@echo "All services stopped."

docker-logs:
	@echo "Showing logs for all services..."
	cd docker && docker-compose logs -f

docker-logs-service:
	@echo "Available services: mongodb, redis, kafka, sentiment, consumer, producer, rest-api"
	@echo "Usage: make docker-logs-service SERVICE=<service-name>"
	@if [ -z "$(SERVICE)" ]; then echo "Please specify SERVICE=<service-name>"; exit 1; fi
	cd docker && docker-compose logs -f $(SERVICE)

docker-status:
	@echo "Checking Docker services status..."
	cd docker && docker-compose ps

docker-clean:
	@echo "Cleaning Docker resources..."
	cd docker && docker-compose down -v --remove-orphans
	docker system prune -f
	@echo "Docker cleanup completed."

docker-restart:
	@echo "Restarting all services..."
	cd docker && docker-compose restart
	@echo "All services restarted."

docker-rebuild:
	@echo "Rebuilding and starting all services..."
	cd docker && docker-compose up -d --build
	@echo "All services rebuilt and started."

# Monitoring Commands
monitoring-up:
	@echo "Starting monitoring stack..."
	cd docker && docker-compose up -d prometheus loki promtail grafana
	@echo "Monitoring stack started!"
	@echo "Grafana: http://localhost:3000 (admin/admin)"
	@echo "Prometheus: http://localhost:9090"
	@echo "Loki: http://localhost:3100"

monitoring-down:
	@echo "Stopping monitoring stack..."
	cd docker && docker-compose stop prometheus loki promtail grafana
	@echo "Monitoring stack stopped."

monitoring-logs:
	@echo "Showing monitoring logs..."
	cd docker && docker-compose logs -f prometheus loki promtail grafana

grafana:
	@echo "Opening Grafana in browser..."
	@echo "URL: http://localhost:3000"
	@echo "Username: admin"
	@echo "Password: admin"
	@open http://localhost:3000 2>/dev/null || echo "Please open http://localhost:3000 in your browser"

# Help
help:
	@echo "Lounge - Comment Sentiment Analysis System"
	@echo "=========================================="
	@echo ""
	@echo "Setup Commands:"
	@echo "  make setup           - Complete development setup (install deps, build)"
	@echo "  make deps            - Download and tidy Go dependencies"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build           - Build all applications"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make clean-all       - Clean everything including logs and temp files"
	@echo ""
	@echo "Test Commands:"
	@echo "  make unit-test       - Run all unit tests"
	@echo "  make unit-test-coverage - Run tests with coverage report"
	@echo "  make unit-test-verbose - Run tests with verbose output"
	@echo "  make unit-test-race  - Run tests with race detection"
	@echo "  make unit-test-short - Run tests in short mode"
	@echo "  make test-models     - Run models tests only"
	@echo "  make test-repository - Run repository tests only"
	@echo "  make test-cache      - Run cache tests only"
	@echo "  make test-env        - Run environment tests only"
	@echo "  make test-kafka      - Run kafka tests only"
	@echo "  make test-services   - Run services tests only"
	@echo ""
	@echo "Run Commands (Local):"
	@echo "  make run             - Build and run all services locally"
	@echo "  make run-custom      - Run with custom configuration"
	@echo "  make start           - Quick start (build + run)"
	@echo "  make run-sentiment   - Run sentiment service only"
	@echo "  make run-producer    - Run producer only"
	@echo "  make run-consumer    - Run consumer only"
	@echo "  make run-rest-api    - Run REST API only"
	@echo "  make run-producer-limited - Run producer with 50 comments"
	@echo "  make run-consumer-debug - Run consumer in debug mode"
	@echo "  make run-rest-api-debug - Run REST API in debug mode"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-build    - Build all Docker images"
	@echo "  make docker-up       - Start all services with Docker Compose"
	@echo "  make docker-down     - Stop all Docker services"
	@echo "  make docker-logs     - Show logs for all services"
	@echo "  make docker-logs-service SERVICE=<name> - Show logs for specific service"
	@echo "  make docker-status   - Check Docker services status"
	@echo "  make docker-restart  - Restart all services"
	@echo "  make docker-rebuild  - Rebuild and start all services"
	@echo "  make docker-clean    - Clean Docker resources and volumes"
	@echo ""
	@echo "Monitoring Commands:"
	@echo "  make monitoring-up   - Start monitoring stack (Prometheus, Loki, Grafana)"
	@echo "  make monitoring-down - Stop monitoring stack"
	@echo "  make monitoring-logs - Show monitoring logs"
	@echo "  make grafana         - Open Grafana in browser"
	@echo ""
	@echo "Management Commands:"
	@echo "  make stop            - Stop all local services gracefully"
	@echo "  make force-stop      - Force stop all local services immediately"
	@echo "  make status          - Check status of all local services"
	@echo "  make docs            - Show API documentation info"
	@echo ""
	@echo "Examples:"
	@echo "  make setup && make run                    # Complete local setup and start"
	@echo "  make docker-up                           # Start everything with Docker"
	@echo "  make docker-logs-service SERVICE=consumer # View consumer logs"
	@echo "  make run-custom                           # Start with custom settings"
	@echo "  make run-producer-limited                 # Generate 50 test comments"
	@echo "  make status                               # Check what's running"
	@echo ""
	@echo "For more information, see README.md"
