package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/cagdasdemirer/lounge/internal"
	"github.com/cagdasdemirer/lounge/internal/services"
	"github.com/cagdasdemirer/lounge/proto/sentiment"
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

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Create and register sentiment service
	sentimentService := services.NewSentimentService(logger)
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
	logger.Info("gRPC server stopped")
}
