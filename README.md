# Lounge - Comment Sentiment Analysis System

A high-performance microservices architecture for real-time comment sentiment analysis built with Go, Kafka, MongoDB, and gRPC.

## 🏗️ System Architecture

*[Diagram will be added here]*

## 🚀 Quick Start

### Prerequisites

**For Local Development:**
- **Go 1.19+**
- **MongoDB 4.4+**
- **Apache Kafka 2.8+**
- **Redis 6.0+** (for sentiment analysis caching)

**For Docker (Recommended):**
- **Docker 20.10+**
- **Docker Compose 2.0+**

### Installation

1. **Clone the repository:**
```bash
git clone <repository-url>
cd lounge
```

2. **Choose your deployment method:**

#### Option A: Docker (Recommended)
```bash
# Start all services with Docker Compose
make docker-up

# Check service status
make docker-status

# View logs
make docker-logs
```

#### Option B: Local Development
```bash
# Install dependencies
make setup

# Create environment file
cp .env.example .env
# Edit .env with your configuration

# Start all services
make run
```

## 📋 Services Overview

### 1. Producer Service (`cmd/producer/`)
**Purpose:** Generates random comments and publishes them to Kafka

**Features:**
- Configurable comment generation (word count, timing)
- Random channel and category assignment
- Graceful shutdown with completion tracking
- Async message publishing

**Configuration:**
```bash
./bin/producer -minWords=2 -maxWords=20 -minMs=100 -maxMs=1000 -stopAfter=1000
```

### 2. Sentiment Service (`cmd/sentiment/`)
**Purpose:** gRPC service for sentiment analysis

**Features:**
- Deterministic sentiment analysis using text hashing
- Configurable sentiment distribution weights
- Confidence scoring based on sentiment type
- High-performance gRPC server
- **Redis caching** for improved performance

**Configuration:**
```bash
./bin/sentiment -port=50051
```

### 3. Consumer Service (`cmd/consumer/`)
**Purpose:** Processes comments through sentiment analysis and stores results

**Features:**
- Kafka message consumption with retry logic
- gRPC client with circuit breaker pattern
- Batch processing for MongoDB writes
- Dead letter queue for failed messages
- Random drop testing (0.5% failure simulation)

**Configuration:**
```bash
./bin/consumer -broker=localhost:9092 -grpc-endpoint=localhost:50051
```

### 4. REST API Service (`cmd/rest-api/`)
**Purpose:** Serves processed comments via HTTP API

**Features:**
- High-performance Gin-based API
- Advanced filtering and pagination
- Rate limiting (100 req/min per IP)
- Swagger documentation
- CORS support and gzip compression

**Configuration:**
```bash
./bin/rest-api -port=8080
```

## 🛠️ Development

### Building

```bash
# Build all services
make build

# Build specific service
go build -o bin/rest-api ./cmd/rest-api
```

### Running Individual Services

```bash
# Start sentiment service
make run-sentiment

# Start producer
make run-producer

# Start consumer
make run-consumer

# Start REST API
make run-rest-api
```

### Testing

```bash
# Run specific package tests (when tests are added)
go test ./internal/services/...
```

### Code Generation

```bash
# Note: Proto files and Swagger docs are committed to the repository
# No need to generate them locally
```

## 📊 API Documentation

### REST API Endpoints

#### Health Check
```http
GET /health
```

#### Get Comments
```http
GET /api/v1/comments
```

**Query Parameters:**
- `sentiment`: Filter by sentiment (`positive`, `negative`, `neutral`, `unknown`)
- `channel`: Filter by channel (`facebook`, `google_maps`, `yelp`, `trip_advisor`, `zomato`, `foursquare`)
- `category`: Filter by category (`taste`, `service`, `ambiance`, `hygiene`, `variety`, `price`)
- `page`: Page number (default: 1)
- `per_page`: Items per page (1-100, default: 20)
- `sort_by`: Sort field (`created_at`, `processed_at`, `received_at`, `confidence`, `sentiment`)
- `sort_order`: Sort order (`asc`, `desc`)

#### Get Comment by ID
```http
GET /api/v1/comments/{comment_id}
```

### Interactive Documentation

Swagger UI is available at: `http://localhost:8080/swagger/index.html`

## 🔧 Configuration

### Environment Variables

Create a `.env` file in the project root:

```env
# MongoDB Configuration
MONGO_URI=mongodb://localhost:27017
MONGO_DATABASE=lounge
MONGO_COLLECTION=processed_comments

# Alternative MongoDB configuration (if not using MONGO_URI)
MONGO_USER=admin
MONGO_PASSWORD=password
MONGO_HOST=localhost
MONGO_PORT=27017

# Kafka Configuration
KAFKA_BROKER=localhost:9092
KAFKA_RAW_TOPIC=comments
KAFKA_PROCESSED_TOPIC=processed-comments

# Service Ports
REST_API_PORT=8080
SENTIMENT_GRPC_PORT=50051

# Rate Limiting
RATE_LIMIT_PER_MINUTE=100

# Redis Configuration (for sentiment analysis caching)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_TTL_HOURS=24
```

### Command Line Flags

Each service supports various command-line flags:

**Producer:**
- `-minWords`: Minimum words in comment (default: 2)
- `-maxWords`: Maximum words in comment (default: 20)
- `-minMs`: Minimum interval between comments (default: 100ms)
- `-maxMs`: Maximum interval between comments (default: 1000ms)
- `-stopAfter`: Stop after N comments (default: 0 = infinite)
- `-broker`: Kafka broker address (default: localhost:9092)
- `-topic`: Kafka topic name (default: comments)

**Consumer:**
- `-broker`: Kafka broker address (default: localhost:9092)
- `-raw-topic`: Raw comments topic (default: comments)
- `-processed-topic`: Processed comments topic (default: processed-comments)
- `-grpc-endpoint`: gRPC sentiment service endpoint (default: localhost:50051)
- `-group-id`: Kafka consumer group ID (default: comment-processor)

**Sentiment Service:**
- `-port`: gRPC server port (default: 50051)

**REST API:**
- `-port`: HTTP server port (default: 8080)

## 📈 Performance Features

### Producer
- **Async Publishing:** Non-blocking Kafka message publishing
- **Configurable Timing:** Adjustable comment generation intervals
- **Graceful Shutdown:** Waits for pending publishes to complete

### Consumer
- **Circuit Breaker:** Prevents cascade failures from gRPC service
- **Batch Processing:** MongoDB writes in batches of 200
- **Retry Logic:** Exponential backoff for failed operations
- **Dead Letter Queue:** Failed messages are preserved for analysis

### Sentiment Service
- **Deterministic Analysis:** Same text always produces same sentiment
- **Weighted Distribution:** Configurable sentiment probability weights
- **High Performance:** Hash-based analysis for speed
- **Redis Caching:** Cache hit rate of 50-90% for repeated text patterns
- **Cache Performance:** ~0.1ms response time for cached results

### REST API
- **Rate Limiting:** 100 requests per minute per IP
- **Caching:** 60-second cache headers
- **Compression:** Gzip compression for all responses
- **Connection Pooling:** Optimized MongoDB connections

## 🔍 Monitoring and Logging

All services use structured logging with Zap logger:

- **Request/Response Logging:** Detailed API request information
- **Performance Metrics:** Query times and processing durations
- **Error Tracking:** Comprehensive error logging with context
- **Circuit Breaker Events:** Service health monitoring

### Log Levels
- **INFO:** Normal operation events
- **WARN:** Recoverable issues (retries, circuit breaker)
- **ERROR:** Failed operations with context
- **DEBUG:** Detailed processing information

## 🚨 Error Handling

### Circuit Breaker Pattern
The consumer implements a circuit breaker for the gRPC sentiment service:
- **Threshold:** 5 consecutive failures
- **Timeout:** 30-second recovery period
- **Behavior:** Pauses message consumption when circuit is open (prevents data quality degradation)

### Dead Letter Queue
Failed messages are sent to a dead letter queue with:
- Error type classification
- Original message preservation
- Timestamp and context information

### Retry Logic
- **gRPC Calls:** 3 retries with exponential backoff
- **MongoDB Operations:** Built-in driver retries
- **Kafka Operations:** Producer retry configuration

## 🏭 Production Considerations

### Security
- **CORS Configuration:** Restrict origins in production
- **Rate Limiting:** Adjust limits based on capacity
- **Environment Variables:** Use secure secret management
- **SSL/TLS:** Enable HTTPS for REST API

### Scalability
- **Horizontal Scaling:** Multiple consumer instances
- **Load Balancing:** Multiple REST API instances
- **Database Indexing:** Optimize MongoDB queries
- **Kafka Partitioning:** Distribute load across partitions

### Monitoring
- **Health Checks:** Implement comprehensive health endpoints
- **Metrics Collection:** Prometheus/Grafana integration
- **Alerting:** Set up alerts for critical failures
- **Log Aggregation:** Centralized logging system

### Deployment
- **Containerization:** Docker images for each service
- **Orchestration:** Kubernetes or Docker Compose
- **Configuration Management:** Environment-specific configs
- **Blue-Green Deployment:** Zero-downtime deployments

## 📁 Project Structure

```
lounge/
├── cmd/                    # Application entry points
│   ├── producer/          # Comment generator service
│   ├── consumer/          # Comment processor service
│   ├── sentiment/         # gRPC sentiment analysis service
│   └── rest-api/          # HTTP API service
├── internal/              # Internal packages
│   ├── db/               # Database layer
│   ├── kafka/            # Kafka client
│   ├── models/           # Data models
│   └── services/         # Business logic
├── docker/               # Docker configuration
│   ├── docker-compose.yml # Main orchestration
│   ├── docker.env        # Environment variables
│   ├── Dockerfile.*      # Service-specific Dockerfiles
│   └── .dockerignore     # Build context exclusions
├── proto/                # Protocol buffer definitions
├── api/                  # Generated API documentation
├── bin/                  # Built binaries
├── scripts/              # Utility scripts
├── Makefile             # Build automation
└── README.md            # This file
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run `go test ./...` to ensure all tests pass
6. Submit a pull request

## 📄 License

MIT License - see LICENSE file for details.

## 🆘 Troubleshooting

### Common Issues

**MongoDB Connection Failed:**
- Check MongoDB is running
- Verify connection string in `.env`
- Ensure network connectivity

**Kafka Connection Failed:**
- Check Kafka is running
- Verify broker address
- Check topic creation

**gRPC Connection Failed:**
- Ensure sentiment service is running
- Check port availability
- Verify network connectivity

**Rate Limit Exceeded:**
- Wait for rate limit reset
- Implement client-side backoff
- Consider increasing rate limits

### Debug Mode

Enable debug logging by setting:
```bash
export GIN_MODE=debug
```

### Service Dependencies

Start services in this order:
1. MongoDB
2. Redis
3. Kafka
4. Sentiment Service
5. Consumer
6. Producer
7. REST API

Or use `make run` to start all services automatically.

## 🔴 Redis Setup

Redis is used to cache sentiment analysis results for improved performance.

### Installation

**Using Docker (Recommended):**
```bash
docker run -d --name redis -p 6379:6379 redis:alpine
```

**Using Homebrew (macOS):**
```bash
brew install redis
brew services start redis
```

**Using apt (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install redis-server
sudo systemctl start redis-server
```

### Configuration

Redis configuration is handled through environment variables with sensible defaults:

| Variable | Default | Description |
|----------|---------|-------------|
| `REDIS_HOST` | `localhost` | Redis server hostname |
| `REDIS_PORT` | `6379` | Redis server port |
| `REDIS_PASSWORD` | `` | Redis password (empty for no auth) |
| `REDIS_DB` | `0` | Redis database number |
| `REDIS_TTL_HOURS` | `24` | Cache retention time in hours |

### How Redis Caching Works

1. **Cache Key**: Uses FNV32 hash of the input text as the cache key
2. **Cache Value**: Stores the complete sentiment analysis response (sentiment + confidence)
3. **TTL**: Configurable retention time (default: 24 hours)
4. **Fallback**: If Redis is unavailable, the service continues without caching

### Performance Benefits

- **Cache Hit**: ~0.1ms response time
- **Cache Miss**: Normal gRPC processing time
- **Expected Hit Rate**: 50-90% for repeated text patterns
- **Memory Usage**: Minimal (only unique text hashes are cached)

### Testing Redis

Test Redis connection:
```bash
redis-cli ping
# Should return: PONG
```

View cached keys:
```bash
redis-cli keys "sentiment:*"
```

### Redis Troubleshooting

**Redis Connection Failed:**
If Redis is not available, the service will log a warning and continue without caching:
```
Redis connection failed, running without cache
```

**Cache Performance Issues:**
- Check Redis memory usage: `redis-cli info memory`
- Monitor cache hit rate in logs
- Adjust TTL based on your use case

## 🐳 Docker Deployment

The entire system can be run using Docker Compose, which is the recommended approach for easy setup and deployment.

### Docker File Structure

All Docker-related files are organized in the `docker/` folder:

```
docker/
├── docker-compose.yml    # Main orchestration file
├── docker.env           # Environment variables
├── Dockerfile.producer  # Producer service
├── Dockerfile.consumer  # Consumer service
├── Dockerfile.sentiment # Sentiment gRPC service
├── Dockerfile.rest-api  # REST API service
└── .dockerignore        # Build context exclusions
```

### Quick Start with Docker

```bash
# Start all services
make docker-up

# Check status
make docker-status

# View logs
make docker-logs

# Stop all services
make docker-down
```

### Docker Services

The Docker setup includes:

| Service | Port | Description |
|---------|------|-------------|
| **MongoDB** | 27017 | Database for processed comments |
| **Redis** | 6379 | Cache for sentiment analysis results |
| **Kafka** | 9092 | Message broker for comment processing (Bitnami) |
| **Sentiment** | 50051 | gRPC sentiment analysis service |
| **Consumer** | - | Processes comments from Kafka |
| **Producer** | - | Generates test comments |
| **REST API** | 8080 | HTTP API for querying comments |

**Note:** Uses Bitnami Kafka (single-node, no Zookeeper required)

### Docker Commands

```bash
# Build all images
make docker-build

# Start all services
make docker-up

# Stop all services
make docker-down

# View logs for all services
make docker-logs

# View logs for specific service
make docker-logs-service SERVICE=consumer

# Check service status
make docker-status

# Restart all services
make docker-restart

# Rebuild and start
make docker-rebuild

# Clean up everything
make docker-clean
```

### Docker Configuration

The Docker setup uses the following configuration:

- **Organized structure** - All Docker files in `docker/` folder
- **Bitnami Kafka** - Single-node setup, no Zookeeper required
- **Multi-stage builds** for optimized image sizes
- **Non-root users** for security
- **Health checks** for all services
- **Persistent volumes** for data storage
- **Network isolation** with custom bridge network
- **Environment variables** for easy configuration

### Environment Variables

Docker services use the `docker/docker.env` file for configuration:

```env
# MongoDB
MONGO_URI=mongodb://admin:password@mongodb:27017/lounge?authSource=admin

# Redis
REDIS_HOST=redis
REDIS_PORT=6379

# Kafka
KAFKA_BROKER=kafka:29092

# Services
REST_API_PORT=8080
SENTIMENT_GRPC_PORT=50051
```

### Data Persistence

Docker volumes are used for data persistence:

- `mongodb_data` - MongoDB data
- `redis_data` - Redis data
- `kafka_data` - Kafka data (Bitnami)

### Monitoring and Logs

```bash
# View all logs
make docker-logs

# View specific service logs
make docker-logs-service SERVICE=rest-api

# Check service health
make docker-status

# Follow logs in real-time
docker-compose logs -f consumer
```

### Troubleshooting Docker

**Services not starting:**
```bash
# Check service status
make docker-status

# View detailed logs
make docker-logs

# Restart specific service
docker-compose restart consumer
```

**Port conflicts:**
```bash
# Check what's using ports
lsof -i :8080
lsof -i :27017
lsof -i :6379
lsof -i :9092
```

**Clean restart:**
```bash
# Stop and remove everything
make docker-clean

# Start fresh
make docker-up
```

**Resource issues:**
```bash
# Check Docker resource usage
docker system df
docker stats

# Clean up unused resources
docker system prune -a
```
