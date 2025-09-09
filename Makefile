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

.PHONY: all build clean deps run run-sentiment run-producer run-consumer run-rest-api stop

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

# Note: Tests will be added later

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
	@echo "Run Commands:"
	@echo "  make run             - Build and run all services"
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
	@echo "Management Commands:"
	@echo "  make stop            - Stop all services gracefully"
	@echo "  make force-stop      - Force stop all services immediately"
	@echo "  make status          - Check status of all services"
	@echo "  make docs            - Show API documentation info"
	@echo ""
	@echo "Examples:"
	@echo "  make setup && make run                    # Complete setup and start"
	@echo "  make run-custom                           # Start with custom settings"
	@echo "  make run-producer-limited                 # Generate 50 test comments"
	@echo "  make status                               # Check what's running"
	@echo ""
	@echo "For more information, see README.md"
