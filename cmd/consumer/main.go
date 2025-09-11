package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cagdasdemirer/lounge/internal"
	"github.com/cagdasdemirer/lounge/internal/db"
	"github.com/cagdasdemirer/lounge/internal/db/repository"
	"github.com/cagdasdemirer/lounge/internal/kafka"
	"github.com/cagdasdemirer/lounge/internal/metrics"
	"github.com/cagdasdemirer/lounge/internal/services"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Load environment variables from .env file
	if err := internal.LoadEnv(); err != nil {
		fmt.Printf("Warning: Failed to load .env file: %v\n", err)
		// Continue execution - environment variables might be set elsewhere
	}

	// Get Kafka URI from environment or use default
	kafkaURI, err := internal.GetKafkaURI()
	if err != nil {
		fmt.Printf("Warning: Failed to get Kafka URI: %v\n", err)
		kafkaURI = "localhost:9092"
	}

	broker := flag.String("broker", kafkaURI, "Kafka broker address")
	rawTopic := flag.String("raw-topic", "raw-comments", "Kafka topic for raw comments")
	processedTopic := flag.String("processed-topic", "processed-comments", "Kafka topic for processed comments")
	// Get gRPC endpoint from environment or use default
	grpcEndpointStr, err := internal.GetGRPCEndpoint()
	if err != nil {
		fmt.Printf("Warning: Failed to get gRPC endpoint: %v\n", err)
		grpcEndpointStr = "localhost:50051"
	}
	grpcEndpoint := flag.String("grpc-endpoint", grpcEndpointStr, "gRPC sentiment analysis endpoint")
	groupID := flag.String("group-id", "comment-processor", "Kafka consumer group ID")
	metricsPort := flag.String("metrics-port", "8082", "Prometheus metrics server port")
	flag.Parse()

	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "ts"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := config.Build()
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting comment processor consumer",
		zap.String("broker", *broker),
		zap.String("raw_topic", *rawTopic),
		zap.String("processed_topic", *processedTopic),
		zap.String("grpc_endpoint", *grpcEndpoint),
		zap.String("group_id", *groupID))

	// Initialize metrics
	metrics.InitMetrics()

	// Start Prometheus metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		logger.Info("Starting Prometheus metrics server", zap.String("port", *metricsPort))
		if err := http.ListenAndServe(":"+*metricsPort, nil); err != nil {
			logger.Error("Failed to start metrics server", zap.Error(err))
		}
	}()

	if err := kafka.EnsureTopic(*broker, *rawTopic, 3, 1, 604800000, "gzip", logger); err != nil {
		logger.Fatal("Failed to ensure raw topic", zap.Error(err))
	}

	if err := kafka.EnsureTopic(*broker, *processedTopic, 3, 1, 604800000, "gzip", logger); err != nil {
		logger.Fatal("Failed to ensure processed topic", zap.Error(err))
	}

	if err := kafka.EnsureTopic(*broker, "dead-letter-queue", 3, 1, 604800000, "gzip", logger); err != nil {
		logger.Fatal("Failed to ensure dead letter queue topic", zap.Error(err))
	}

	// Create gRPC connection with retry
	var grpcConn *grpc.ClientConn
	for i := 0; i < 5; i++ {
		conn, err := grpc.Dial(*grpcEndpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err == nil {
			grpcConn = conn
			break
		}

		logger.Warn("Failed to connect to gRPC server, retrying...",
			zap.Int("attempt", i+1),
			zap.Int("max_retries", 5),
			zap.Error(err))

		if i < 4 {
			time.Sleep(time.Duration(i+1) * time.Second) // Exponential backoff
		}
	}
	if grpcConn == nil {
		logger.Fatal("Failed to connect to gRPC server after 5 attempts")
	}
	defer grpcConn.Close()

	// Create MongoDB client with retry
	var mongoClient *db.MongoDB
	for i := 0; i < 5; i++ {
		client, err := db.NewMongoDB(logger)
		if err == nil {
			mongoClient = client
			break
		}

		logger.Warn("Failed to create MongoDB client, retrying...",
			zap.Int("attempt", i+1),
			zap.Int("max_retries", 5),
			zap.Error(err))

		if i < 4 {
			time.Sleep(time.Duration(i+1) * time.Second) // Exponential backoff
		}
	}
	if mongoClient == nil {
		logger.Fatal("Failed to create MongoDB client after 5 attempts")
	}

	// Create MongoDB repository
	mongoRepo := repository.NewProcessedCommentDB(mongoClient, logger)

	// Create comment processor
	processor := services.NewCommentProcessor(grpcConn, mongoRepo, *broker, *processedTopic, "dead-letter-queue", logger)
	defer processor.Close() // Clean up processor resources

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create pausable consumer
	consumer := kafka.NewPausableConsumer(processor.ProcessMessage, *broker, *rawTopic, *groupID, logger)

	// Set circuit breaker for immediate checking
	consumer.SetCircuitBreaker(processor)

	// Start circuit breaker monitoring goroutine
	go func() {
		ticker := time.NewTicker(1 * time.Second) // Check every 1 second
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Only pause if circuit breaker is open and consumer is not already paused
				if processor.IsCircuitBreakerOpen() && !consumer.IsPaused() {
					logger.Info("Circuit breaker is open, pausing consumer to prevent new message consumption")
					consumer.SetPaused(true)
				} else if !processor.IsCircuitBreakerOpen() && consumer.IsPaused() {
					logger.Info("Circuit breaker is closed, resuming consumer")
					consumer.SetPaused(false)
				}
			}
		}
	}()

	// Start pausable consumer
	go func() {
		consumer.Run(ctx)
	}()

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutting down consumer...")
	cancel()

	// Give some time for graceful shutdown
	time.Sleep(2 * time.Second)

	// Explicitly close MongoDB connection with logging
	logger.Info("Closing MongoDB connection...")
	if err := mongoClient.Close(); err != nil {
		logger.Error("Failed to close MongoDB connection", zap.Error(err))
	} else {
		logger.Info("MongoDB connection closed successfully")
	}

	logger.Info("Consumer stopped")
}
