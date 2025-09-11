package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cagdasdemirer/lounge/internal"
	"github.com/cagdasdemirer/lounge/internal/cache"
	"github.com/cagdasdemirer/lounge/internal/metrics"
	"github.com/cagdasdemirer/lounge/internal/services"
	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
)

func main() {
	// Load environment variables from .env file
	if err := internal.LoadEnv(); err != nil {
		fmt.Printf("Warning: Failed to load .env file: %v\n", err)
		// Continue execution - environment variables might be set elsewhere
	}

	port := flag.String("port", "50051", "gRPC server port")
	metricsPort := flag.String("metrics-port", "8083", "Prometheus metrics server port")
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

	logger.Info("Starting sentiment analysis gRPC server", zap.String("port", *port))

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

	// Get Redis configuration
	redisHost, redisPort, redisPassword, redisDB, ttlHours, err := internal.GetRedisConfig()
	if err != nil {
		logger.Fatal("Failed to get Redis configuration", zap.Error(err))
	}

	// Create Redis cache
	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)
	redisCache := cache.NewRedisSentimentCache(redisAddr, redisPassword, redisDB, logger)

	// Test Redis connection
	ctx := context.Background()
	if err := redisCache.TestConnection(ctx); err != nil {
		logger.Warn("Redis connection failed, running without cache", zap.Error(err))
		redisCache = nil // Disable cache if Redis is not available
	} else {
		logger.Info("Redis cache enabled",
			zap.String("address", redisAddr),
			zap.Int("db", redisDB),
			zap.Int("ttl_hours", ttlHours))
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Get rate limit from environment
	rateLimit, err := internal.GetSentimentRateLimit()
	if err != nil {
		logger.Fatal("Failed to get sentiment rate limit", zap.Error(err))
	}

	// Create and register sentiment service
	var sentimentService *services.SentimentService
	if redisCache != nil {
		ttl := time.Duration(ttlHours) * time.Hour
		sentimentService = services.NewSentimentServiceWithCacheAndRateLimit(logger, redisCache, ttl, rateLimit)
	} else {
		sentimentService = services.NewSentimentServiceWithRateLimit(logger, rateLimit)
	}
	sentiment.RegisterSentimentServiceServer(grpcServer, sentimentService)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		lis, err := net.Listen("tcp", ":"+*port)
		if err != nil {
			logger.Fatal("Failed to listen", zap.Error(err))
		}

		logger.Info("gRPC server listening", zap.String("address", lis.Addr().String()))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("Failed to serve", zap.Error(err))
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutting down gRPC server...")
	grpcServer.GracefulStop()

	// Close Redis connection if available
	if redisCache != nil {
		if err := redisCache.Close(); err != nil {
			logger.Error("Failed to close Redis connection", zap.Error(err))
		} else {
			logger.Info("Redis connection closed")
		}
	}

	logger.Info("gRPC server stopped")
}
