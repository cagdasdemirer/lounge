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

.PHONY: all build clean test deps proto swagger run run-sentiment run-producer run-consumer run-rest-api stop

all: proto build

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

# Run tests
test:
	$(GOTEST) -v ./...

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Generate protobuf files
proto:
	@echo "Generating protobuf files..."
	$(PROTOC) --go_out=. --go-grpc_out=. $(PROTO_FILES)
	@echo "Protobuf files generated successfully"

# Install protobuf dependencies
install-proto:
	@echo "Installing protobuf dependencies..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Protobuf dependencies installed"

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	swag init -g cmd/rest-api/main.go -o api
	@echo "Swagger documentation generated successfully"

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

# Help
help:
	@echo "Available commands:"
	@echo "  make proto        - Generate Go code from protobuf files"
	@echo "  make build        - Build all applications"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make test         - Run tests"
	@echo "  make deps         - Download and tidy dependencies"
	@echo "  make install-proto - Install protobuf dependencies"
	@echo "  make swagger      - Generate Swagger documentation"
	@echo "  make run          - Build and run all services"
	@echo "  make run-sentiment - Run sentiment service only"
	@echo "  make run-producer  - Run producer only"
	@echo "  make run-consumer  - Run consumer only"
	@echo "  make run-rest-api  - Run REST API only"
	@echo "  make stop          - Stop all services gracefully"
	@echo "  make force-stop    - Force stop all services immediately"
	@echo "  make help          - Show this help message"
